# Play with go

## [go-fatal-output.go](./go-fatal-output.go)

```console
$ go run go-fatal-output.go
panic: fff eee

goroutine 1 [running]:
main.main()
        .../go-playground/go-fatal-output.go:6 +0x40
exit status 2
```
- <https://github.com/golang/go/blob/d3d4e7b0d10d5587093b769ed600bd3b0a3fd9c1/src/runtime/time.go#L1112>
- <https://github.com/golang/go/blob/d3d4e7b0d10d5587093b769ed600bd3b0a3fd9c1/src/runtime/panic.go#L1090>

## [go1.23-timer-bug_test.go](./go1.23-timer-bug_test.go)

```console
$ go test -v go1.23-timer-bug_test.go
=== RUN   TestMultiWakeupTicker
goroutines: 80
--- PASS: TestMultiWakeupTicker (4.29s)
=== RUN   TestMultiWakeupTimer
goroutines: 80
--- PASS: TestMultiWakeupTimer (0.42s)
PASS
ok      command-line-arguments  4.986s
```

- commits
  - [[release-branch.go1.23] runtime,time: use atomic.Int32 for isSending (621856) · Gerrit Code Review](https://go-review.googlesource.com/c/go/+/621856)
  - [[release-branch.go1.23] runtime: don't frob isSending for tickers (620137) · Gerrit Code Review](https://go-review.googlesource.com/c/go/+/620137)
- readings
  - [How Do They Do It: Timers in Go | Gopher Academy Blog](https://blog.gopheracademy.com/advent-2016/go-timers/)

## [server-shutdown-before-listen.go](./server-shutdown-before-listen.go)

```console
$ go run server-shutdown-before-listen.go
2026/11/28 17:08:28 Listening to signal...
2026/11/28 17:08:28 Shutting down server...
2026/11/28 17:08:28 Shutting down server... Done
2026/11/28 17:08:28 Waiting for 1 second...
2026/11/28 17:08:29 Starting server...
2026/11/28 17:08:29 HTTP server ListenAndServe error with ErrServerClosed: http: Server closed
^C2026/11/28 17:08:34 Bye!
```
