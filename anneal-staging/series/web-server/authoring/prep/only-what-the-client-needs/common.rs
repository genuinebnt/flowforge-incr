const DATE: &str = "Thu, 01 Jan 2026 10:00:00 GMT";

fn file(len: u64) -> FileInfo<'static> {
    FileInfo { tag: "\"v7\"", last_modified: DATE, len }
}

fn get() -> Ask<'static> {
    Ask { method: "GET", if_none_match: None, if_modified_since: None, range: None }
}

fn range(value: &str, len: u64) -> Plan {
    plan(&Ask { range: Some(value), ..get() }, &file(len))
}

fn part(first: u64, last: u64) -> Plan {
    Plan::Part { first, last }
}
