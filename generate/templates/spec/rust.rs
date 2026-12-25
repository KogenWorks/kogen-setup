use std::process::Command;

#[test]
fn starter_greeting() {
    let output = Command::new(env!("CARGO_BIN_EXE_{{app}}"))
        .output()
        .expect("failed to execute binary");
    assert!(output.status.success());
    assert_eq!(String::from_utf8_lossy(&output.stdout), "Hello, world!\n");
}
