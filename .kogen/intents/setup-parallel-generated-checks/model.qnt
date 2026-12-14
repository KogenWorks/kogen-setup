module checkSchedule {
  type Status = Idle | Running | Passed | Failed | Stopped
  var format: Status
  var compile: Status
  var credo: Status
  var tests: Status
  var configured: bool
  var interrupted: bool

  val active = format == Running or compile == Running or credo == Running or tests == Running
  pure def done(s) = s == Passed or s == Failed
  pure def stop(s) = if (s == Running) Stopped else s
  action init = all {
    nondet c = oneOf(Set(true, false))
    configured' = c,
    format' = Idle, compile' = Idle, credo' = Idle, tests' = Idle, interrupted' = false,
  }
  action step = any {
    all {
      not(interrupted), format == Idle,
      format' = Running, compile' = compile, credo' = credo, tests' = tests,
      configured' = configured, interrupted' = interrupted,
    },
    all {
      not(interrupted), compile == Idle,
      compile' = Running, format' = format, credo' = credo, tests' = tests,
      configured' = configured, interrupted' = interrupted,
    },
    all {
      not(interrupted), configured, done(format), credo == Idle,
      credo' = Running, format' = format, compile' = compile, tests' = tests,
      configured' = configured, interrupted' = interrupted,
    },
    all {
      not(interrupted), compile == Passed, tests == Idle,
      tests' = Running, format' = format, compile' = compile, credo' = credo,
      configured' = configured, interrupted' = interrupted,
    },
    all {
      not(interrupted), active,
      nondet s = oneOf(Set(Passed, Failed))
      any {
        all { format == Running, format' = s, compile' = compile, credo' = credo, tests' = tests },
        all { compile == Running, compile' = s, format' = format, credo' = credo, tests' = tests },
        all { credo == Running, credo' = s, format' = format, compile' = compile, tests' = tests },
        all { tests == Running, tests' = s, format' = format, compile' = compile, credo' = credo },
      },
      configured' = configured, interrupted' = interrupted,
    },
    all {
      active, interrupted' = true, configured' = configured,
      format' = stop(format), compile' = stop(compile), credo' = stop(credo), tests' = stop(tests),
    },
  }
  val devExclusive = credo != Idle implies (configured and done(format))
  val testReadiness = tests != Idle implies compile == Passed
  val interruptedClean = interrupted implies not(active)
}
