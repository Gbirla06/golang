# Phase 6 — Practice tasks (Structs & methods)

1. **Rectangle type** — Struct `Rectangle{width, height float64}`; methods `Area()`, `Perimeter()` value receivers.
2. **Bank withdraw** — Struct `Account` with balance; pointer receiver `Withdraw(amount float64) error` if insufficient funds.
3. **Constructor** — `NewBook(title, author string, pages int) *Book` validating non-empty title.
4. **Embedding** — `Person` + embedded in `Employee` with extra field `ID`; set and read promoted fields.
5. **JSON round-trip** — Struct with tags; `json.Marshal` / `Unmarshal` to `[]byte` and verify fields.
6. **Stringer** — `type Celsius float64` with `String() string` showing `°C`.
7. **Compare structs** — Two `Point{x,y}`; `==` works; document why two `[]int` fields in a struct still compare by value.
8. **Method sets** — Same method on `T` vs `*T`; call from `T` value and document compiler help.
9. **Slice of structs** — `[]Student` sorted by `Grade` descending using `sort.Slice`.
10. **Optional pointer field** — Struct with `*time.Time` “optional” field; JSON omit when nil using `omitempty`.

**Stretch:** Tiny `Shape` interface + `Circle` and `Rectangle` (preview of Phase 7).
