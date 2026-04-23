# Phase 2 — Practice tasks (Variables, types, constants, strings)

Put solutions in `02-basics/` as `task_01.go` … or a `solutions/` subfolder. Use `go run task_01.go`.

1. **Swap with `:=`** — Two ints `a`, `b`; swap without a temp variable (use tuple assignment).
2. **Zero values** — Declare `var` for `int`, `string`, `bool`, `*int`; print each with `%#v` or `%T` and value.
3. **Celsius input** — Hard-code a Celsius float; print Fahrenheit using the formula from `07_temperature_converter.go` logic (rewrite yourself).
4. **Minutes to hours** — `minutes := 135`; print hours and remaining minutes using `/` and `%`.
5. **Iota weekdays** — `const` block with `iota` for `Mon`..`Sun`; print their numeric values.
6. **Bit flags** — Define `Read`, `Write`, `Exec` as `1<<iota`; combine `Read|Write` and print the int and binary (`%b`).
7. **String builder** — Build `"Go" + version` using `strings.Builder` and 3 `WriteString` calls; print result.
8. **Atoi safety** — Read string `"  42  "` after `strings.TrimSpace`; use `strconv.Atoi`; handle error and print int.
9. **Rune count** — String with emoji; print `len(s)` vs `utf8.RuneCountInString(s)` and explain in a comment.
10. **Calculator** — Two floats and an operator rune `+ - * /`; switch on operator and print result (handle divide-by-zero).

**Stretch:** Parse a `NAME=VALUE` line from a string using `strings.SplitN` and print both parts.
