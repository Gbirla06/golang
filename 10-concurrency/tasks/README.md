# Phase 10 — Practice tasks (Concurrency)

1. **WaitGroup batch** — Launch 50 goroutines incrementing `atomic` counter; verify 50 with `WaitGroup`.
2. **Channel pipeline** — `nums -> square -> print` with two goroutines and two channels; close properly.
3. **Buffered limit** — Producer faster than consumer: buffer size 3; observe blocking with `Println` timestamps.
4. **Select timeout** — `select` between `work()` channel and `time.After(100ms)`; cancel slow work.
5. **Mutex map** — Goroutines adding keys to `map[string]int` under `sync.Mutex`; compare wrong way with `-race` (expect race).
6. **Once config** — `sync.Once` loading config from fake function; call `Load()` from many goroutines once.
7. **Context cancel** — Long `for` loop in goroutine checking `ctx.Done()`; cancel from main after 50ms.
8. **Worker pool** — Fixed workers processing jobs `1..20` from channel; collect results via channel or WaitGroup.
9. **Fan-out** — Split slice of inputs into N workers, fan-in results (slice of sums or processed strings).
10. **Rate limit** — Ticker every 200ms allowing one request from channel of “tasks”.

**Stretch:** `sync.Pool` for reusing `[]byte` buffers in a tight loop (measure with `time.Now()`).

**Safety:** Run your mutex/race task with `go run -race .` when you intentionally create a race.
