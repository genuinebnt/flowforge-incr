package engine

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"flowforge/internal/analysis"
	"flowforge/internal/workflow"
)

// persistTimeout bounds the writes that must survive cancellation.
const persistTimeout = 10 * time.Second

// DefaultParallelism is the per-execution limit when none is set.
const DefaultParallelism = 4

// Executor runs executions, running independent tasks at the same time.
//
// # Concurrency design
//
// One goroutine, the coordinator, owns everything: the claim, the counts of
// unfinished dependencies and the ready queue. Worker goroutines do nothing but
// run a task and send back the result.
//
//	coordinator --start--> worker --result--> coordinator
//
// Because only one goroutine touches state, there are no locks, and the claim
// (one database connection, which is not safe for concurrent use) is never
// shared.
//
// Port note: the same shape in async Rust is one task that owns the state and
// awaits a set of spawned jobs. Look at JoinSet.
type Executor struct {
	Store  Store
	Runner Runner
	// MaxParallel bounds the tasks of one execution running at once. Zero means
	// DefaultParallelism.
	MaxParallel int
	// Policy chooses among ready tasks. The zero value means in-order.
	Policy analysis.Policy
	// Workers, if set, is a pool shared by every execution using it: a task
	// holds one slot while it runs, so cap(Workers) bounds the tasks running in
	// the whole process. Create it with make(chan struct{}, n).
	//
	// A buffered channel is a counting semaphore: sending takes a slot,
	// receiving returns one. Blocked senders are served in arrival order, so no
	// execution can starve the others.
	//
	// Port note: compare tokio's Semaphore and its owned permits.
	Workers chan struct{}
	// Drain, once closed, asks for a gentle stop: start no more tasks, let the
	// running ones finish, then return ErrInterrupted. Cancelling ctx remains
	// the forceful stop. A nil channel never fires.
	Drain <-chan struct{}
	// Claimed, if set, is called once ownership has been obtained.
	Claimed func()
	// Observe, if set, is called after each change is persisted. It is only
	// called from the coordinator, so it needs no locking.
	Observe func(Event)
}

// Execute starts or resumes an execution and runs it to a terminal status,
// which it returns. Tasks already recorded as succeeded are not run again. A
// finished execution is returned unchanged.
//
// It never starts a task before all of its dependencies have succeeded, and
// never runs more than MaxParallel at once. Every goroutine it starts has
// returned by the time it returns.
//
// A task error fails the execution, cancels the tasks still running, and is not
// an error from Execute. If ctx is cancelled with the cause
// ErrCancelRequested, or cancellation was requested through the store, the
// execution is cancelled. Any other cancellation returns ErrInterrupted and
// leaves the execution resumable.
func (e *Executor) Execute(ctx context.Context, executionID string) (Status, error) {
	claim, err := e.Store.Claim(ctx, executionID)
	if err != nil {
		return "", interrupted(ctx, err)
	}
	defer claim.Release()
	if e.Claimed != nil {
		e.Claimed()
	}

	exec := claim.Execution()
	if exec.Status.Terminal() {
		return exec.Status, nil
	}
	if exec.CancelRequested {
		return cancelExecution(ctx, claim)
	}
	plan, err := newPlan(exec.Tasks)
	if err != nil {
		return "", err
	}
	policy := e.Policy
	if policy.Score == nil {
		policy = analysis.InOrder
	}
	// Scored once, over the whole graph, before anything runs.
	plan.scores = policy.Score(plan.tasks)
	r := &run{Executor: e, claim: claim, plan: plan, id: executionID}
	return r.loop(ctx)
}

// run is the state of one call to Execute. Only the coordinator touches it.
type run struct {
	*Executor
	id      string
	claim   Claim
	plan    *plan
	running map[int]bool // positions of tasks being worked on
}

type outcome struct {
	task int
	err  error
}

func (r *run) loop(ctx context.Context) (Status, error) {
	limit := r.MaxParallel
	if limit <= 0 {
		limit = DefaultParallelism
	}
	r.running = map[int]bool{}
	results := make(chan outcome, limit) // buffered, so a worker never blocks
	slots := r.Workers
	if slots == nil {
		slots = make(chan struct{}, limit) // no shared pool: never the tighter bound
	}

	// Cancelling workCtx stops every worker, whatever the reason.
	workCtx, stopWork := context.WithCancel(ctx)
	// This runs on every way out: stop the workers, then wait for each one. No
	// goroutine may outlive Execute.
	defer func() {
		stopWork()
		for range r.running {
			<-results
		}
	}()

	draining := false
	drain := r.Drain
	for {
		if ctx.Err() != nil {
			return r.stopped(ctx, results, stopWork)
		}
		// Checked here as well as in the select: when several cases are ready,
		// select picks one at random, and a drain must win over starting work.
		select {
		case <-drain:
			draining, drain = true, nil
		default:
		}
		wanting := !draining && r.plan.hasReady() && len(r.running) < limit
		if !wanting && len(r.running) == 0 {
			break // nothing running and nothing ready
		}

		// A nil channel is never ready, so this disables the "take a slot" case
		// when there is nothing to start.
		var acquire chan<- struct{}
		if wanting {
			acquire = slots
		}

		// Waiting for a slot and waiting for results must be the same wait. A
		// coordinator that blocked only on the pool could not save finished work,
		// and if every coordinator did that while their tasks needed saving,
		// nothing would move.
		//
		// Work that is ready but has no slot simply stays in the plan. That is
		// the backpressure: no goroutine is created until it can run.
		select {
		case <-ctx.Done():
			return r.stopped(ctx, results, stopWork)

		case <-drain:
			draining, drain = true, nil // nil: do not select a closed channel again

		case acquire <- struct{}{}:
			i, _ := r.plan.next()
			task := r.plan.tasks[i]
			// Record the start before doing the work.
			if err := r.claim.StartTask(ctx, task.ID); err != nil {
				<-slots // we took it and will not use it
				switch {
				case errors.Is(err, ErrCancelRequested):
					stopWork()
					return cancelExecution(ctx, r.claim)
				case ctx.Err() != nil:
					return r.stopped(ctx, results, stopWork)
				}
				return "", err
			}
			r.observe(Event{TaskID: task.ID, Status: Running})
			r.running[i] = true
			go func() {
				err := runWithTimeout(workCtx, r.Runner, r.id, task)
				<-slots // the work is over; saving it needs no worker slot
				results <- outcome{i, err}
			}()

		case o := <-results:
			delete(r.running, o.task)
			task := r.plan.tasks[o.task]
			if o.err != nil {
				if ctx.Err() != nil {
					return r.stopped(ctx, results, stopWork)
				}
				return r.fail(ctx, task, o.err, stopWork)
			}
			if err := r.succeed(ctx, o.task); err != nil {
				return "", err
			}
		}
	}

	if !r.plan.finished() {
		if draining {
			return "", ErrInterrupted // what is left stays pending for the next owner
		}
		// A validated graph always has something ready until all is done.
		return "", fmt.Errorf("%w: tasks remain but none is ready", ErrConflict)
	}
	if err := persist(ctx, r.claim.Succeed); err != nil {
		return "", err
	}
	return Succeeded, nil
}

func (r *run) succeed(ctx context.Context, i int) error {
	id := r.plan.tasks[i].ID
	// The work is done, so record it even if ctx has just been cancelled.
	if err := persist(ctx, func(ctx context.Context) error { return r.claim.SucceedTask(ctx, id) }); err != nil {
		return err
	}
	r.plan.complete(i) // only now may its dependents become ready
	r.observe(Event{TaskID: id, Status: Succeeded})
	return nil
}

// fail ends the execution because of one task. The others are told to stop;
// the deferred wait in loop collects them.
func (r *run) fail(ctx context.Context, task workflow.Task, cause error, stopWork func()) (Status, error) {
	stopWork()
	if err := persist(ctx, func(ctx context.Context) error {
		return r.claim.FailTask(ctx, task.ID, cause.Error())
	}); err != nil {
		return "", err
	}
	r.observe(Event{TaskID: task.ID, Status: Failed, Error: cause.Error()})
	return Failed, nil
}

// stopped handles a context that ended before the work did. It first waits for
// the workers, and records any that managed to succeed: their effects have
// happened, and forgetting that would make them run again.
func (r *run) stopped(ctx context.Context, results <-chan outcome, stopWork func()) (Status, error) {
	stopWork()
	for len(r.running) > 0 {
		o := <-results
		delete(r.running, o.task)
		if o.err == nil {
			if err := r.succeed(ctx, o.task); err != nil {
				return "", err
			}
		}
	}
	if errors.Is(context.Cause(ctx), ErrCancelRequested) {
		return cancelExecution(ctx, r.claim)
	}
	// Tasks that did not finish stay running and are retried on resume.
	return "", ErrInterrupted
}

func (e *Executor) observe(ev Event) {
	if e.Observe != nil {
		e.Observe(ev)
	}
}

// ErrTaskTimeout is the cause when a task exceeds its time limit.
var ErrTaskTimeout = errors.New("timed out")

// runWithTimeout enforces the task's time limit through its context.
//
// This is cooperative. A Runner that ignores its context runs on, and the
// engine waits for it: a goroutine cannot be killed from outside. Work that
// cannot be trusted to stop needs a separate process.
func runWithTimeout(ctx context.Context, runner Runner, executionID string, task workflow.Task) error {
	if task.Timeout() == 0 {
		return runner.Run(ctx, executionID, task)
	}
	limited, cancel := context.WithTimeoutCause(ctx, task.Timeout(), ErrTaskTimeout)
	defer cancel()
	err := runner.Run(limited, executionID, task)
	// The cause says whose deadline it was: ours, or the execution stopping.
	if err != nil && errors.Is(context.Cause(limited), ErrTaskTimeout) {
		return fmt.Errorf("%w after %v", ErrTaskTimeout, task.Timeout())
	}
	return err
}

// plan tracks which tasks are ready. It is Kahn's algorithm from step 05 again,
// but paused between steps: a node's dependents are released when its work
// really finishes.
type plan struct {
	tasks      []workflow.Task
	waiting    []int   // unfinished dependencies of each task
	dependents [][]int // who waits for each task
	ready      []int   // positions ready to start, in ascending order
	scores     []int64 // the policy's score for each task; nil means all equal
	left       int     // tasks not yet succeeded
}

// newPlan rebuilds the progress of a stored execution. It also checks the
// stored order: running a task before its dependency is the one thing this
// system must never do.
func newPlan(states []TaskState) (*plan, error) {
	n := len(states)
	p := &plan{
		tasks: make([]workflow.Task, n), waiting: make([]int, n),
		dependents: make([][]int, n),
	}
	position := make(map[string]int, n)
	done := make([]bool, n)
	for i, s := range states {
		p.tasks[i] = s.Task
		done[i] = s.Status == Succeeded
		for _, dep := range s.Task.DependsOn {
			u, ok := position[dep]
			if !ok {
				return nil, fmt.Errorf("%w: task %s is ordered before its dependency %s", ErrConflict, s.Task.ID, dep)
			}
			if done[i] && !done[u] {
				return nil, fmt.Errorf("%w: task %s succeeded before its dependency %s", ErrConflict, s.Task.ID, dep)
			}
			if !done[u] {
				p.waiting[i]++
				p.dependents[u] = append(p.dependents[u], i)
			}
		}
		position[s.Task.ID] = i
		if !done[i] {
			p.left++
			if p.waiting[i] == 0 {
				p.ready = append(p.ready, i)
			}
		}
	}
	return p, nil
}

func (p *plan) hasReady() bool { return len(p.ready) > 0 }

// next removes and returns the ready task with the highest score. Ties go to
// the one first in execution order, because ready is kept in that order.
//
// This scans the ready list: O(ready) per start. A priority queue would be
// O(log ready). Measure before changing it.
func (p *plan) next() (int, bool) {
	if len(p.ready) == 0 {
		return 0, false
	}
	best := 0
	for k := 1; k < len(p.ready); k++ {
		if p.scores != nil && p.scores[p.ready[k]] > p.scores[p.ready[best]] {
			best = k
		}
	}
	i := p.ready[best]
	p.ready = slices.Delete(p.ready, best, best+1)
	return i, true
}

func (p *plan) complete(i int) {
	p.left--
	for _, v := range p.dependents[i] {
		p.waiting[v]--
		if p.waiting[v] == 0 {
			at, _ := slices.BinarySearch(p.ready, v)
			p.ready = slices.Insert(p.ready, at, v)
		}
	}
}

func (p *plan) finished() bool { return p.left == 0 }

func cancelExecution(ctx context.Context, claim Claim) (Status, error) {
	if err := persist(ctx, claim.Cancel); err != nil {
		return "", err
	}
	return Cancelled, nil
}

// persist runs a write on a context that ignores the caller's cancellation but
// still has a deadline.
func persist(ctx context.Context, write func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), persistTimeout)
	defer cancel()
	return write(ctx)
}

// interrupted reports err as ErrInterrupted when cancellation caused it.
func interrupted(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%w: %w", ErrInterrupted, err)
	}
	return err
}
