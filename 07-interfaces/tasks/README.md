# Phase 7 — Practice tasks (Interfaces)

1. **Stringer zoo** — Three types (`Dog`, `Cat`, `Bird`) each with `String() string`; print `[]fmt.Stringer`.
2. **Area polymorphism** — `Shape` with `Area() float64`; `Circle`, `Rectangle`; function `TotalArea(shapes []Shape) float64`.
3. **Type assert** — `func describe(v interface{})` using `switch v.(type)` for `int`, `string`, `[]int`.
4. **Writer adapter** — Type wrapping `*bytes.Buffer` implementing custom `WriteLog(msg string) error` using underlying `Write`.
5. **Sort books** — `[]Book` with `sort.Interface` by `Title` then by `Year`.
6. **Minimal interface** — Define tiny `Greeter` with `Greet() string`; two implementations; store in `[]Greeter`.
7. **Any slice print** — `PrintAll(items []any)` printing type and value per element.
8. **Error as interface** — Variable of type `error` holding custom `type MyError struct{ Msg string }` with `Error() string`.
9. **Compose interfaces** — `ReadCloser` style: two small interfaces embedded into one; mock struct implementing all.
10. **Plugin registry** — `map[string]func() string` or map to small interface; register and invoke by name.

**Stretch:** Implement `io.Writer` on a type that uppercases written bytes before storing.
