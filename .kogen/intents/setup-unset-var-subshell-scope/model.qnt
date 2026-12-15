module subshellScope {
  var present: bool
  var parents: List[bool]
  var root: bool

  action start(initial: bool): bool = all {
    present' = initial,
    parents' = [],
    root' = initial,
  }

  action init = {
    nondet initial = Set(false, true).oneOf()
    start(initial)
  }

  action enter = all {
    present' = present,
    parents' = parents.append(present),
    root' = root,
  }

  action change(newValue: bool): bool = all {
    present' = newValue,
    parents' = parents,
    root' = if (parents.length() == 0) newValue else root,
  }

  action leave = all {
    parents.length() > 0,
    present' = parents.nth(parents.length() - 1),
    parents' = parents.slice(0, parents.length() - 1),
    root' = root,
  }

  action step = any { enter, change(true), change(false), leave }

  val RootIsolated = if (parents.length() == 0) present == root else parents.nth(0) == root
  val reportsUnset = not(present)

  run assignmentTest = start(false)
    .then(enter)
    .then(change(true))
    .expect(not(reportsUnset))
    .then(leave)
    .expect(reportsUnset)

  run unsetTest = start(true)
    .then(enter)
    .expect(not(reportsUnset))
    .then(change(false))
    .expect(reportsUnset)
    .then(leave)
    .expect(not(reportsUnset))
}
