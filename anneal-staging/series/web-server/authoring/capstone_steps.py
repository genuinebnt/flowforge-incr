STEPS = [
{
'slug': 'read-one-request', 'title': 'Read one request', 'level': 'medium', 'stage': 'protocol',
'tags': ['HTTP/1.1', 'parsing', 'enums'],
'teaches': ['A parser as a pure function from bytes to "need more", "here is one, using n bytes" or "never".', 'Checking each part of the request line and headers instead of splitting and hoping.'],
'follow_up': '1) Which of your checks would a lenient parser skip, and what could an attacker do with each? 2) Why does the function take bytes and not a &str?',
'hints': [('approach', 'Find the end of the head first. Nothing about the headers or the body can be judged before the blank line is there.'),
          ('rust', '`windows(4).position(..)` finds the blank line; `let [a, b, c] = parts[..] else { .. }` demands exactly three parts; `split_once(\':\')` cuts a header.'),
          ('edge', 'The body is bytes, not text: only the head must be UTF-8. The bytes used end where this request ends, even if more follow.')],
'explanation': 'The head ends at the first blank line. Only that part is turned into text, so a binary body cannot make the request invalid. The function never keeps state: the caller owns the buffer and drops the bytes it used.',
'time': 'O(bytes in the buffer)', 'space': 'O(size of the request)',
'statement': '''
**Capstone, step 1 of 10.** Over ten steps you build an HTTP/1.1 server using only the standard library. This step reads one request from bytes already in memory.

Write `parse_request(buf, limits)`, `Request::header` and `HttpError::status` (400, 414, 431, 413 in the order the variants are listed). `limits` is used from the next step on.

- A request is a request line, header lines, an empty line, and a body. Every line ends in CRLF. Everything before the body (the head) must be UTF-8.
- The request line is `METHOD target VERSION` with exactly one space between the parts. The method is one or more upper-case ASCII letters, the target starts with `/`, the version is `HTTP/1.1` or `HTTP/1.0`.
- A header is `name:value`. The name is not empty and holds no spaces or control bytes (so no space before the colon). Spaces and tabs around the value are removed. Names are stored in lower case; all headers are kept in order. `header(name)` finds the first with that name in any case.
- HTTP/1.1 requires a `Host` header.
- `path` is the target up to the first `?`; `query` is the rest, without the `?`.
- The body is `Content-Length` bytes long, or empty without that header.
- Return `Done(request, used)` for a whole request at the front of `buf`; `used` counts its bytes only. Return `Bad(HttpError::BadRequest)` for a complete head that breaks a rule, and `Incomplete { expect_continue: false }` while bytes are missing.
''',
'wrong': {
    'consumes_the_whole_buffer': [('Parsed::Done(req, end)', 'Parsed::Done(req, buf.len())')],
    'whole_buffer_must_be_text': [('std::str::from_utf8(&buf[..head_end])', 'std::str::from_utf8(buf).map(|s| &s[..head_end])')],
    'host_not_required': [('if minor == 1 && req.header("host").is_none() {', 'if false {')],
    'lenient_header_names': [("if name.is_empty() || name.bytes().any(|b| b <= b' ' || b == 0x7f) {", 'if name.trim().is_empty() {'), ('name.to_ascii_lowercase(), value', 'name.trim().to_ascii_lowercase(), value')],
},
},
{
'slug': 'pieces-and-limits', 'title': 'Handle pieces and limits', 'level': 'medium', 'stage': 'protocol',
'tags': ['incremental parsing', 'limits', 'chunked encoding', 'request smuggling'],
'teaches': ['A limit has to fire while the input is still incomplete, or it limits nothing.', 'The answer for a prefix must never contradict the answer for the whole.', 'Two ways of giving a body length make two programs disagree about where a request ends.'],
'follow_up': '1) Your parser rescans from the start after every read. What does that cost for a request sent one byte at a time, and what state would remove it? 2) How would you fuzz the rule "once refused, always refused"?',
'hints': [('approach', 'For every limit ask two questions: what do I answer when the end has arrived, and what when it has not? Both answers must agree for every way of cutting the bytes.'),
          ('rust', 'A line that has not ended yet may already hold the `\\r` of its CRLF; do not count it. `bytes().all(|b| b.is_ascii_digit())` before `parse`, because `parse` accepts a leading `+`.'),
          ('edge', 'A chunk size, its extension and the trailer section can all grow without the body growing. Bound each. Refuse an announced size over the limit before its data arrives.')],
'explanation': 'Every limit is checked on the part that has arrived, with the same threshold it uses on the complete input, so splitting the bytes cannot change the answer. Chunk lines are capped at 64 bytes and trailers at the head limit, so the buffer a peer can force the server to hold is bounded.',
'time': 'O(n) per call, O(n^2) over many small reads', 'space': 'O(limits)',
'statement': '''
**Capstone, step 2 of 10.** Bytes now arrive in pieces, and not every peer is friendly. Extend `parse_request`. Step 1 keeps working.

**Pieces.** Any strict prefix of an acceptable request is `Incomplete`. Once some bytes are `Bad`, every longer buffer starting with them is `Bad` with the same error. `expect_continue` is true only when the head is complete, it has `Expect: 100-continue` (any case) and the body is not all there.

**Limits** (`Limits`; reaching one is fine, passing it is not), enforced even when the end has not arrived:
- request line, without CRLF: `max_request_line`, else `UriTooLong`;
- the whole head including the blank line: `max_header_bytes`, else `HeaderTooLarge`; also more than `max_headers` header lines;
- body: `max_body`, else `BodyTooLarge`, as soon as its size is announced. A length too large to fit a number is also `BodyTooLarge`.

**Strictness** (all `BadRequest`): a header line starting with a space or tab; a `Content-Length` that is not only ASCII digits; two `Content-Length` headers that differ (equal ones are fine); more than one `Transfer-Encoding`, one that is not exactly `chunked` (any case), one on HTTP/1.0, or one together with `Content-Length`.

**Chunked bodies.** With `Transfer-Encoding: chunked` the body is a series of chunks: a line with the size in hexadecimal (1 to 8 digits, nothing before them), optionally followed by `;` and an extension to be ignored, then that many bytes, then CRLF. A size of 0 ends the series; after it come zero or more trailer lines (ignored) and an empty line. A size line longer than 64 bytes without its CRLF is `BadRequest`. The trailer section, including the empty line, may not exceed `max_header_bytes` (`HeaderTooLarge`). `body` is the chunks joined.
''',
'wrong': {
    'limit_counts_the_half_arrived_crlf': [("tail.len() - usize::from(tail.last() == Some(&b'\\r'))", 'tail.len()')],
    'limits_only_when_complete': [('None if open_line_len(buf) > limits.max_request_line => return Parsed::Bad(UriTooLong),', ''), ('return if buf.len() > limits.max_header_bytes { Parsed::Bad(HeaderTooLarge) } else { incomplete };', 'return incomplete;')],
    'unbounded_trailers': [('return if buf.len() - trailers > limits.max_header_bytes { Err(HttpError::HeaderTooLarge) } else { Ok(None) };', 'return Ok(None);'), ('if pos - trailers > limits.max_header_bytes {', 'if false {')],
    'chunk_line_limit_only_while_incomplete': [('if end > MAX_CHUNK_LINE {', 'if false {')],
    'first_content_length_wins': [('if length.is_some_and(|earlier| earlier != n) {\n                return Parsed::Bad(BadRequest);\n            }\n            length = Some(n);', 'length = Some(length.unwrap_or(n));')],
    'size_checked_after_the_data': [('        if size > limits.max_body - body.len() {\n            return Err(HttpError::BodyTooLarge);\n        }\n', ''), ('        body.extend_from_slice(&have[..size]);', '        body.extend_from_slice(&have[..size]);\n        if body.len() > limits.max_body {\n            return Err(HttpError::BodyTooLarge);\n        }')],
},
},
{
'slug': 'write-responses', 'title': 'Write responses', 'level': 'medium', 'stage': 'protocol',
'tags': ['io::Write', 'builder', 'chunked encoding', 'trait objects'],
'teaches': ['Writing through `impl Write` so the same code serves a socket and a test.', '`write_all` and `write` are different promises.', 'Streaming means each piece has left before the next one is made.'],
'follow_up': '1) What happens if a header value holds CRLF, and where would you stop that? 2) When would you gather the head and a small body into one write, and why?',
'hints': [('approach', 'Build the head in a `Vec<u8>`, then decide the body from the status, `head_only` and the kind of body.'),
          ('rust', '`write!` works on a `Vec<u8>` because it implements `io::Write`. A chunk is the length in hex, CRLF, the bytes, CRLF; a final `0` line and an empty line end the body.'),
          ('edge', 'An empty chunk is the end marker, so skip empty pieces. 1xx, 204 and 304 have no body and no length.')],
'explanation': 'The head is assembled in memory and sent with `write_all`. A stream is pulled one piece at a time and flushed after each, so the first piece reaches the client before the last exists, and a failed write stops the iterator.',
'time': 'O(bytes written)', 'space': 'O(largest piece)',
'statement': '''
**Capstone, step 3 of 10.** Turn a `Response` into bytes. Write the `Response` methods, `write_response` and `error_response`. `reason` is given.

- The builder methods return the response; `header` appends (repeats are kept). `text` sets `Content-Type: text/plain; charset=utf-8`. `header_value` finds the first header in any case.
- `write_response(out, response, head_only, keep_alive)` writes `HTTP/1.1 <status> <reason>`, the response's headers in order, `Connection: keep-alive` or `Connection: close`, the framing header, an empty line and the body, with CRLF line ends. It returns the number of bytes written. `out` may accept only part of a buffer per call. The first write error is returned.
- `Bytes` and `Empty` bodies are framed with `Content-Length`.
- A `Stream` body is sent with `Transfer-Encoding: chunked`. Each piece must be written and flushed before the next piece is asked from the iterator. When writing fails, stop asking. Empty pieces send nothing.
- `head_only` (a HEAD request): the same head, including the framing header, and no body bytes.
- Statuses 1xx, 204 and 304 have no body and no framing header.
- `error_response(e)` is a text response with the status of `e`.
''',
'wrong': {
    'write_may_be_partial': [('    out.write_all(&head)?;\n    out.flush()?;\n    Ok(head.len() as u64)', '    let n = out.write(&head)?;\n    out.flush()?;\n    Ok(n as u64)')],
    'collects_the_stream_first': [('for piece in pieces {', 'for piece in pieces.collect::<Vec<_>>() {')],
    'never_flushes_between_pieces': [('                    out.write_all(&frame)?;\n                    out.flush()?;', '                    out.write_all(&frame)?;')],
    'empty_piece_ends_the_body': [('                    if piece.is_empty() {\n                        continue; // an empty chunk would end the body\n                    }\n', '')],
    'length_on_304': [('    if !bodyless {\n        write!(head', '    if true {\n        write!(head')],
},
},
{
'slug': 'routes-and-shared-steps', 'title': 'Routes and shared steps', 'level': 'medium', 'stage': 'protocol',
'tags': ['closures', 'trait objects', 'middleware', 'catch_unwind'],
'teaches': ['Storing closures of different types as `Box<dyn Fn + Send + Sync>`.', 'A chain of steps as functions that are handed "the rest".', 'A panic boundary is just another step, and its place in the chain matters.'],
'follow_up': '1) Why must handlers be `Send + Sync` here? 2) What does `AssertUnwindSafe` promise, and when would that promise be false?',
'hints': [('approach', 'Match segment by segment. Remember which methods matched the path but not the request, to choose between 404 and 405.'),
          ('rust', 'To run the steps, split the slice: the first step gets a closure that runs the rest. `&|r| run(rest, r)` is a `&dyn Fn`.'),
          ('edge', 'A `:name` segment does not match an empty segment, `*name` may match nothing, and a trailing slash adds an empty segment.')],
'explanation': 'A pattern is a list of segments, matched left to right. The chain is recursion over a slice of boxed steps: each receives a `Next` that runs what is inside it, so it can skip it, change its input, call it twice or wrap it in `catch_unwind`.',
'time': 'O(routes x path segments) per request', 'space': 'O(routes + steps)',
'statement': '''
**Capstone, step 4 of 10.** Choose a handler for a request, and wrap all handlers in shared steps.

**Router.** `add(method, pattern, handler)`. A pattern is segments separated by `/`: literal text, `:name` (one non-empty segment) or, last only, `*name` (the rest of the path joined with `/`, possibly nothing). The whole path must match, and `/a` and `/a/` differ. `dispatch` uses the first route added whose pattern and method both match, handing the captured values to the handler as `Params`. For a HEAD request with no matching HEAD route, the first matching GET route is used. If only the pattern matches somewhere, answer 405 with an `Allow` header listing those routes' methods once each, in the order added, joined with `, `. Otherwise 404.

**App.** `App::new(router).wrap(a).wrap(b)`: `a` is outermost. A step gets the request and `next`; it may call `next` zero, one or several times, with this request or another, and may change the response. `handle` runs the chain. `App` is shared between threads.

- `catch_panics()`: a step that turns a panic in anything inside it into a 500 whose body does not repeat the panic message. Panics outside it are not its business.
- `request_ids()`: sets `X-Request-Id` on the response: the request's own value if it is 1 to 64 characters from `A-Z a-z 0-9 - _`, otherwise a new id starting `req-`, different each time.
''',
'wrong': {
    'prefix_is_enough': [('(path.len() == self.pattern.len()).then_some(Params(found))', 'Some(Params(found))')],
    'param_matches_empty': [('Some(value) if !value.is_empty() =>', 'Some(value) =>')],
    'always_404': [('        } else if allowed.is_empty() {', '        } else if true {')],
    'steps_run_inside_out': [('match steps.split_first() {', 'match steps.split_last() {')],
    'panic_message_in_the_body': [('Err(_) => Response::text(500, "500 Internal Server Error\\n"),', 'Err(e) => Response::text(500, format!("{}", e.downcast_ref::<&str>().copied().unwrap_or("panic"))),')],
},
},
{
'slug': 'serve-one-client', 'title': 'Serve one client', 'level': 'hard', 'stage': 'server',
'tags': ['TcpListener', 'TcpStream', 'lingering close', 'HTTP/1.0'],
'teaches': ['A read returns whatever has arrived, so reading and parsing form a loop.', 'Closing a socket that holds unread input resets the connection, and the reset can destroy your last reply.', 'One client must not be able to stop the server.'],
'follow_up': '1) What do FIN and RST each tell the other side? 2) Which client behaviour still blocks this server completely, and what will the next two steps do about it?',
'hints': [('approach', 'A background thread accepts. For each stream: read into a growing buffer, parse after every read, reply once, close.'),
          ('rust', 'Bind to `127.0.0.1:0` and ask `local_addr()`. `read` returning `Ok(0)` is the end of the stream. `Shutdown::Write` sends your end of stream while you can still read.'),
          ('edge', 'Before dropping the stream, read away what the client is still sending, but not for ever. A panic in one connection must not end the accept loop.')],
'explanation': 'The server is the parser and the writer joined by a read loop. The close is the subtle part: the server sends its end of stream, then drains for a bounded time, so the kernel has no unread bytes that would make it send a reset. Each connection runs under `catch_unwind`.',
'time': 'O(request + response) per connection', 'space': 'O(limits)',
'statement': '''
**Capstone, step 5 of 10.** Put the server on the network. `Server::start(config, app)` listens on a free port of 127.0.0.1 and serves on background threads; `addr()` tells where. The tests do not stop it yet (that is step 10).

- Read until `parse_request` (with `config.limits`) has a whole request, however the bytes are split. Handle it with `app.handle`, send the response with `Connection: close`, and close.
- For a HEAD request send no body.
- An HTTP/1.0 client cannot read chunks: send it a streamed body with `Content-Length` instead.
- A bad request gets `error_response` and the connection closes.
- A client that goes away before its request is complete gets no reply.
- Every reply the server sends must reach a client that reads it, followed by a normal end of stream, **even if the client sent more bytes than the server read** (up to at least 60 KB).
- Nothing one client does, and no panicking handler, may stop the server from serving the next one.

One client at a time is enough in this step.
''',
'wrong': {
    'drops_with_unread_input': [('fn close_politely(mut stream: TcpStream) {\n', 'fn close_politely(mut stream: TcpStream) {\n    if true {\n        return;\n    }\n')],
    'a_panic_ends_the_server': [('let _ = catch_unwind(AssertUnwindSafe(|| serve_connection(&shared, stream)));', 'serve_connection(&shared, stream);')],
    'one_read_is_one_request': [('            Parsed::Incomplete { .. } => {}\n        }', '            Parsed::Incomplete { .. } => {\n                if !buf.is_empty() {\n                    let _ = write_response(&mut stream, Response::new(400), false, false);\n                    return;\n                }\n            }\n        }')],
    'chunks_for_http_1_0': [('if minor == 0 && matches!', 'if minor == 9 && matches!')],
},
},
{
'slug': 'many-clients-and-overload', 'title': 'Serve many clients, and say when full', 'level': 'hard', 'stage': 'server',
'tags': ['thread pool', 'sync_channel', 'try_send', 'load shedding', 'panic isolation'],
'teaches': ['A fixed number of workers behind a bounded queue keeps threads and memory independent of the number of clients.', 'Refusing early is better than waiting without bound.', 'Even the refusal needs care: it must arrive, and it must not slow down accepting.'],
'follow_up': '1) What should `Retry-After` be, and what happens if every refused client obeys it exactly? 2) How would you choose workers and queue length from a latency target?',
'hints': [('approach', 'One acceptor hands streams to the workers through a bounded channel. When the hand-over fails because it is full, the stream goes to the refusal path instead.'),
          ('rust', 'A `std::sync::mpsc::sync_channel` receiver can be shared as `Arc<Mutex<Receiver<_>>>`. Mind how long the lock guard lives: `let job = rx.lock().unwrap().recv();` drops it at the semicolon, a `match` on that expression does not.'),
          ('edge', 'Writing the 503 and closing takes time. Do it somewhere a silent or slow client cannot delay `accept`.')],
'explanation': 'Workers take streams from one bounded channel; the guard is released before the connection is served, so they really run in parallel. A full channel means refusal: the stream goes to a separate rejector thread, which writes 503 and closes politely.',
'time': 'O(1) hand-over per connection', 'space': 'O(workers + queue_cap)',
'statement': '''
**Capstone, step 6 of 10.** `Config` gains `workers` (default 4) and `queue_cap` (default 16, at least 1).

- Up to `workers` connections are served at the same time. The number of threads must not grow with the number of clients.
- Up to `queue_cap` further connections wait. When all workers are busy and `queue_cap` connections are waiting, a new connection is answered `503 Service Unavailable` with `Retry-After: 1` and closed. Accepted connections are all served.
- As in step 5, the 503 must reach the client followed by a normal end of stream, whether its request was already on the way, is sent as the refusal arrives, or never comes. (A server cannot wait for ever for bytes sent much later.)
- A refused client must not keep the server from accepting and refusing others.
- A panic while serving a connection costs no worker.
''',
'wrong': {
    'lock_held_while_serving': [('        let job = receiver.lock().unwrap_or_else(|e| e.into_inner()).recv();\n        let Ok(stream) = job else {\n            return;\n        };\n        let _ = catch_unwind(AssertUnwindSafe(|| serve_connection(shared, stream)));', '        let guard = receiver.lock().unwrap_or_else(|e| e.into_inner());\n        let Ok(stream) = guard.recv() else {\n            return;\n        };\n        let _ = catch_unwind(AssertUnwindSafe(|| serve_connection(shared, stream)));')],
    'waits_when_full': [('        if let Err(TrySendError::Full(stream)) = workers.try_send(stream) {\n            // if even the rejector is swamped the connection is simply dropped\n            let _ = rejector.try_send(stream);\n        }', '        let _ = &rejector;\n        let _ = workers.send(stream);')],
    'drops_the_refused': [('            let _ = rejector.try_send(stream);\n', '            let _ = &rejector;\n            drop(stream);\n')],
    'a_panic_kills_a_worker': [("        shared.app.handle(&request)", "        shared.app.handle(&request)")],
    'refusal_without_lingering': [('        if write_response(&mut stream, response, false, false).is_ok() {\n            close_politely(stream);\n        }', '        let _ = write_response(&mut stream, response, false, false);')],
},
},
{
'slug': 'keep-connections-open', 'title': 'Keep connections open, with time limits', 'level': 'hard', 'stage': 'server',
'tags': ['keep-alive', 'pipelining', 'timeouts', '100-continue', 'slow loris'],
'teaches': ['After each reply the bytes already received are the start of the next request.', 'A read timeout only measures silence; a deadline has to be checked on every turn of the loop.', 'An idle connection and a half-sent request need different clocks.'],
'follow_up': '1) A worker is tied to a connection while it is open. What does that do with 1,000 idle clients, and what do event loops change? 2) Why is `max_requests_per_conn` useful behind a load balancer?',
'hints': [('approach', 'Parse what you hold before reading again. Keep two instants: when the connection became idle, and when the current request began.'),
          ('rust', 'Before each read, compute the time left to the current deadline; if none is left, act, else `set_read_timeout(left)`. A timeout of zero is an error in std. Timeouts arrive as `WouldBlock` or `TimedOut`.'),
          ('edge', 'A client that sends one byte every few milliseconds never lets a read time out. Send `100 Continue` once per request.')],
'explanation': 'The loop first consumes complete requests from the buffer, so pipelining needs nothing special. The deadline is chosen by whether a request has begun and is checked before every read, which is what stops a client that drips bytes.',
'time': 'O(bytes) per request, with a rescan per read', 'space': 'O(limits) per connection',
'statement': '''
**Capstone, step 7 of 10.** One connection now carries many requests. `Config` gains `idle_timeout` (default 5 s), `request_timeout` (default 2 s) and `max_requests_per_conn` (default 100).

- HTTP/1.1 connections stay open unless the request's `Connection` header lists `close`. HTTP/1.0 connections close unless it lists `keep-alive`. The header is a comma-separated list, in any case. The response's `Connection` header says what the server will do.
- Pipelined requests are answered in order. A request already received is answered without waiting for more bytes.
- The response to request number `max_requests_per_conn` on a connection says `close`, and the connection closes.
- When a request has `Expect: 100-continue` and its body is not all there, send `HTTP/1.1 100 Continue` and an empty line, once for that request.
- A bad request gets its error reply after the replies to the requests before it, and the connection closes.
- **Idle:** if no byte of a next request has arrived `idle_timeout` after the connection opened or after the last reply, close without sending anything.
- **Slow:** if a request is not complete `request_timeout` after its first byte arrived, reply `408` and close, **however the bytes are arriving**.
- Replies sent before closing must still reach the client (step 5).
''',
'wrong': {
    'deadline_only_when_a_read_times_out': [('        if left.is_zero() {\n            if started.is_some() {', '        if left.is_zero() && started.is_none() {\n            if started.is_some() {'),
        ('let _ = stream.set_read_timeout(Some(left.max(Duration::from_millis(1))));', 'let _ = stream.set_read_timeout(Some(if started.is_some() { config.request_timeout } else { left.max(Duration::from_millis(1)) }));'),
        ('            Err(e) if matches!(e.kind(), ErrorKind::WouldBlock | ErrorKind::TimedOut | ErrorKind::Interrupted) => {}\n            Err(_) => return,\n        }\n    }\n}', '            Err(e) if matches!(e.kind(), ErrorKind::WouldBlock | ErrorKind::TimedOut) && started.is_some() => {\n                final_reply(stream, Response::text(408, "408 Request Timeout\\n"));\n                return;\n            }\n            Err(e) if matches!(e.kind(), ErrorKind::WouldBlock | ErrorKind::TimedOut | ErrorKind::Interrupted) => {}\n            Err(_) => return,\n        }\n    }\n}')],
    'throws_away_the_pipeline': [('                    buf.drain(..used);', '                    let _ = used;\n                    buf.clear();')],
    'continue_on_every_read': [('if expect_continue && !sent_continue {', 'if expect_continue {\n                        let _ = sent_continue;')],
    'close_token_is_case_sensitive': [('.any(|t| t.trim().eq_ignore_ascii_case(token))', '.any(|t| t.trim() == token)')],
    'request_clock_starts_at_connect': [('            Some(at) => at + config.request_timeout,', '            Some(_) => idle_since + config.request_timeout,')],
},
},
{
'slug': 'serve-files', 'title': 'Serve files', 'level': 'hard', 'stage': 'server',
'tags': ['std::fs', 'path traversal', 'ETag', 'conditional GET', 'Range'],
'teaches': ['Checking the text of a path is not enough: links are resolved by the file system.', 'Compare paths by components, never as strings.', 'A validator lets the client ask "has it changed?" and get a 304 instead of the file.'],
'follow_up': '1) What can change between `canonicalize` and `read`? 2) This reads the whole file into memory. What changes to stream a large one, and what happens to ranges?',
'hints': [('approach', 'Decode, refuse suspicious segments, join, resolve the real path, and only then check it is inside the resolved root.'),
          ('rust', '`Path::starts_with` compares whole components. `fs::canonicalize` resolves links, for the root too. `fs::metadata(&path)?` has `is_file()` and `modified()`, a `SystemTime`; `duration_since(UNIX_EPOCH)` turns it into a number for the tag.'),
          ('edge', 'Decide the order: unchanged first, then the range. An unreadable range header is ignored; a readable one that starts past the end is 416.')],
'explanation': 'Two layers keep requests inside the folder: refusing `..` after decoding, and comparing the resolved path with the resolved root by components, which catches links. Then the validators are checked, and only then the range.',
'time': 'O(file size)', 'space': 'O(file size)',
'statement': '''
**Capstone, step 8 of 10.** Write `serve_static(root, raw, request)`, which answers a request for the file named by `raw`, a still percent-encoded path relative to `root`. `http_date` is given. A route like `GET /static/*path` calls it.

**The path.** Percent-decode `raw` once. A `%` not followed by two hex digits, or a result that is not UTF-8, is 400. A decoded NUL or backslash is 403. Split at `/`; empty and `.` segments are ignored; any `..` segment is 403. A path that, after links are followed, lies outside the folder `root` resolves to is 403. A link that stays inside works. A missing path, or one that is not a file, is 404. Nothing outside the folder is ever sent.

**A found file** is `200` with `Content-Type` by extension (`txt`: `text/plain; charset=utf-8`, `html`: `text/html; charset=utf-8`, `json`: `application/json`, else `application/octet-stream`), `Accept-Ranges: bytes`, `Last-Modified: http_date(modification time)` and a quoted `ETag` that changes when the file's length or modification time does.

**Unchanged.** If the request has `If-None-Match` (a comma-separated list; a `W/` prefix is ignored; `*` matches) and it matches, answer 304 with the validator headers and no body. Only without `If-None-Match`, an `If-Modified-Since` equal to the current `Last-Modified` also gives 304. This comes before ranges.

**Ranges**, for GET only. `Range: bytes=a-b` (inclusive), `bytes=a-` or `bytes=-n` (the last n bytes). An end past the file is cut to it. A satisfiable range gives 206 with `Content-Range: bytes a-b/len`. A start at or past the end, `-0`, or any suffix of an empty file gives 416 with `Content-Range: bytes */len`. Anything else (several ranges, another unit, `b < a`, not digits) is ignored: 200. Numbers may be too large to fit; treat them as very large.
''',
'wrong': {
    'checks_text_before_decoding': [('    let Some(decoded) = percent_decode(raw) else {', '    if raw.split(\'/\').any(|s| s == "..") {\n        return forbidden();\n    }\n    let Some(decoded) = percent_decode(raw) else {'), ('            ".." => return forbidden(),', '            ".." => {\n                path.pop();\n            }')],
    'follows_links_out': [('    if !real.starts_with(&root) {', '    if !path.starts_with(&root) {')],
    'compares_paths_as_text': [('    if !real.starts_with(&root) {', '    if !real.to_string_lossy().starts_with(&*root.to_string_lossy()) {')],
    'date_beats_tag': [('        Some(tags) => tags.split(\',\').map(str::trim).any(|t| t == "*" || t.strip_prefix("W/").unwrap_or(t) == etag),', '        Some(tags) => tags.split(\',\').map(str::trim).any(|t| t == "*" || t.strip_prefix("W/").unwrap_or(t) == etag) || request.header("if-modified-since") == Some(last_modified.as_str()),')],
    'range_on_head': [('Some(header) if request.method == "GET" => byte_range', 'Some(header) => byte_range')],
    'suffix_means_from_zero': [('Some(n) if n > 0 && len > 0 => Range::Part(len.saturating_sub(n), len - 1),', 'Some(n) if n > 0 && len > 0 => Range::Part(0, n.min(len - 1)),')],
},
},
{
'slug': 'report-what-is-happening', 'title': 'Report what is happening', 'level': 'hard', 'stage': 'server',
'tags': ['histogram', 'atomics', 'RAII guard', 'Prometheus text format'],
'teaches': ['Percentiles from fixed memory, with a known error.', 'Count before the client can see the result, or a test (and a dashboard) can read stale numbers.', 'A guard that undoes in `Drop` keeps a gauge right on every exit path.'],
'follow_up': '1) The report reads many counters one by one. What can be inconsistent in it, and does it matter? 2) Why are percentiles from two servers not something you can average, and what can you add up instead?',
'hints': [('approach', 'Counters at the points where things happen: accept, refuse, take from the queue, answer. The report is built from them on demand.'),
          ('rust', 'For fixed memory with a bounded relative error, give each power of two a fixed number of slots; `leading_zeros` finds the power. The report\'s own buckets can be separate exact counters.'),
          ('edge', '`le` means "less than or equal", and each bucket line includes all smaller ones. A gauge raised on entry must fall on every way out, also by panic.')],
'explanation': 'The log-linear histogram gives quantiles within one eighth using 496 counters for the whole u64 range. The exposition buckets are exact counters, summed when rendering, because a log-linear slot can straddle a bound. Gauges use a drop guard.',
'time': 'O(1) per record, O(slots) per report', 'space': 'O(1)',
'statement': '''
**Capstone, step 9 of 10.** Measure the server. `Config` gains `metrics: Arc<Metrics>`; the server records into it. `metrics_handler(metrics)` is a handler serving `metrics.render()` with `Content-Type: text/plain; version=0.0.4`.

**`Histogram`** uses memory that does not grow with the number of records and takes any `u64`. `record` takes `&self` and is safe from many threads. `sum` saturates. For `0.0 <= q <= 1.0`, let the exact value be the one of rank `max(1, ceil(q * count))` in sorted order: `quantile(q)` is at least that value, at most that value plus an eighth of it (rounded down), and never above the largest recorded value. Empty: 0.

**The report** is Prometheus text: lines `name value`, and before each metric `# TYPE name counter|gauge|histogram`.

| Name | Meaning |
|---|---|
| `http_connections_accepted_total` (counter) | connections accepted, refused ones included |
| `http_connections_rejected_total` (counter) | connections refused because the server was full |
| `http_connections_active` (gauge) | connections a worker is serving now |
| `http_queue_depth` (gauge) | accepted connections waiting for a worker |
| `http_requests_total` (counter) | final responses sent: handler replies, error replies, 408 and 503; not `100 Continue` |
| `http_requests_reused_total` (counter) | requests that were not the first on their connection |
| `http_responses_total{class="Nxx"}` (counter) | the same responses by status class, `1xx` to `5xx`, all five always listed |
| `http_request_duration_us` (histogram) | time spent in `app.handle`, in microseconds |
| `http_request_duration_us_p50`, `..._p99` (gauge) | quantiles of those times |

The histogram has lines `http_request_duration_us_bucket{le="B"}` for B = 100, 250, 500, 1000, 2500, 5000, 10000, 50000, 100000 and `+Inf`, in that order; each counts the durations **less than or equal to** B. Then `..._sum` and `..._count`.

A response is counted before it is written, so a client that has received it finds it counted. The report served by a request does not yet count that request.
''',
'wrong': {
    'buckets_not_cumulative': [('cumulative += load(&self.durations.buckets[i]);', 'cumulative = load(&self.durations.buckets[i]);')],
    'powers_of_two_only': [('seen += slot.load(Ordering::SeqCst);\n            if seen >= rank {\n                return slot_top(i).min(max);', 'seen += slot.load(Ordering::SeqCst);\n            if seen >= rank {\n                return slot_top(i).checked_next_power_of_two().unwrap_or(u64::MAX).min(max);')],
    'counts_after_writing': [('                    metrics.count_response(response.status);\n                    let keep', '                    let status = response.status;\n                    let keep'), ('                    if write_response(&mut stream, response, request.method == "HEAD", keep).is_err() {\n                        return;\n                    }\n', '                    if write_response(&mut stream, response, request.method == "HEAD", keep).is_err() {\n                        return;\n                    }\n                    std::thread::sleep(Duration::from_millis(3));\n                    metrics.count_response(status);\n')],
    'gauge_never_falls': [('        self.0.fetch_sub(1, Ordering::SeqCst);\n    }\n}', '    }\n}')],
    'refusals_not_counted': [('        metrics.count_response(503);\n', '')],
},
},
{
'slug': 'shut-down-cleanly', 'title': 'Shut down cleanly', 'level': 'hard', 'stage': 'server',
'tags': ['graceful shutdown', 'JoinHandle', 'Drop', 'AtomicBool'],
'teaches': ['A blocked `accept` has to be woken; a flag alone wakes nobody.', 'Closing the sending side of a channel is how queued work gets finished before workers exit.', 'Shutdown is done only when every thread has been joined.'],
'follow_up': '1) What would you add so that shutdown always returns within a fixed time, even with a handler that never returns? 2) How does a load balancer learn to stop sending you traffic before you stop accepting?',
'hints': [('approach', 'Set a flag, make `accept` return, let the acceptor drop the senders, then join in an order that lets each thread finish.'),
          ('rust', 'Connecting to your own address wakes `accept`. Keep every `JoinHandle`. `shutdown(self)` and `Drop` can share one path.'),
          ('edge', 'A queued connection whose request has already arrived must be answered, so do not close a connection for being idle before you have tried to read from it. Idle reads need to return often enough to notice the flag.')],
'explanation': 'The acceptor leaves its loop and drops the listener and both senders, so workers drain the queue and then see a disconnected channel. Connections read in short slices and close when idle and stopping; a half-sent request is still bounded by the request timeout. Joining all threads makes the return mean something.',
'time': 'bounded by the running handlers and the request timeout', 'space': 'O(threads)',
'statement': '''
**Capstone, step 10 of 10: the whole core server.** Add `Server::shutdown(self)`; dropping a `Server` does the same. All tests of the earlier steps run here too.

When shutdown starts:
- new connections are refused soon, even while requests are still being handled;
- requests being handled are finished, and their responses say `Connection: close`;
- connections already accepted and waiting for a worker are served: a request that has arrived is answered, with `close`;
- idle connections are closed promptly, whatever `idle_timeout` is;
- a request that is only partly received may still complete, within `request_timeout`. A client that keeps dripping bytes cannot delay shutdown beyond that.

`shutdown` returns only when every thread the server started has ended; after it returns, the server holds nothing of the `App`.

**Optional afterwards** (not graded): a thread-per-connection mode, a load generator that reports throughput and latency percentiles, and an async server reusing your parser and router.
''',
'wrong': {
    'never_wakes_accept': [('        let _ = TcpStream::connect_timeout(&self.addr, Duration::from_secs(1));\n', '')],
    'does_not_join': [('        for t in self.threads.drain(..) {\n            let _ = t.join();\n        }', '        self.threads.clear();')],
    'idle_connections_keep_it_open': [('                if buf.is_empty() && shared.stopping.load(Ordering::SeqCst) {', '                if false {')],
    'closes_queued_before_reading': [('        let _ = stream.set_read_timeout(Some(left.clamp(Duration::from_millis(1), SLICE)));', '        if buf.is_empty() && shared.stopping.load(Ordering::SeqCst) {\n            return;\n        }\n        let _ = stream.set_read_timeout(Some(left.clamp(Duration::from_millis(1), SLICE)));')],
    'in_flight_says_keep_alive': [(' && !shared.stopping.load(Ordering::SeqCst);\n                    if write_response', ';\n                    if write_response')],
},
},
]

# step 6: a worker that does not survive a panic
STEPS[5]['wrong']['a_panic_kills_a_worker'] = [('        let _ = catch_unwind(AssertUnwindSafe(|| serve_connection(shared, stream)));', '        serve_connection(shared, stream);')]
