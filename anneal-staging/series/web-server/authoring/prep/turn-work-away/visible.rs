#[test]
fn items_are_handled() {
    let seen = Arc::new(Mutex::new(Vec::new()));
    let s = seen.clone();
    let service = Service::start(1, 8, move |i: u32| s.lock().unwrap().push(i));
    for i in 0..5 {
        service.offer(i).unwrap();
    }
    service.close();
    check!("five items, one worker", seen.lock().unwrap().clone(), vec![0, 1, 2, 3, 4]);
}

#[test]
fn the_room_fills_and_then_offers_are_refused() {
    let hold = Hold::default();
    let service = busy(&hold, 1, 2);
    let got = within(move || {
        let got = (service.offer(10), service.offer(11), service.offer(12), service.waiting());
        hold.open();
        got
    });
    check!("1 worker busy, room 2", got, Some((Ok(()), Ok(()), Err(12), 2)));
}

#[test]
fn workers_run_at_the_same_time() {
    let hold = Hold::default();
    let service = busy(&hold, 3, 1);
    check!("three inside at once", hold.wait_for(3).len(), 3);
    hold.open();
    service.close();
}

#[test]
fn close_handles_what_was_accepted() {
    let hold = Hold::default();
    let service = busy(&hold, 1, 4);
    for i in 1..5 {
        service.offer(i).unwrap();
    }
    hold.open();
    let totals = within(move || service.close());
    check!("totals", totals, Some(Totals { accepted: 5, refused: 0, handled: 5, panicked: 0 }));
}

#[test]
fn a_panic_costs_only_its_item() {
    let service = Service::start(1, 8, |i: u32| assert!(i != 1, "item 1 is bad"));
    for i in 0..4 {
        service.offer(i).unwrap();
    }
    check!("totals", within(move || service.close()), Some(Totals { accepted: 4, refused: 0, handled: 3, panicked: 1 }));
}
