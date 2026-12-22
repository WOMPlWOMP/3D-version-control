pub fn assemble_names(res: String) -> Vec<String> {
    let mut vec = Vec::new();
    let separator = '|';

    let mut curr = String::from("");
    for c in res.chars() {
        if c == separator {
            vec.push(curr);
            curr = String::from("");
        }
        else {
            curr.push(c);
        }
    }

    vec.push(curr);

    vec
}