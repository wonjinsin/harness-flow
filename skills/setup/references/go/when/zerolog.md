Read when: the logger is Zerolog.

# Zerolog

`internal/pkg/logger/zerolog.go` sits in the package of [logging.md](../logging.md)'s code and
reuses its `location`. Startup calls `New(os.Stdout)` once, before any record, to make the root
`log` of [dependencies.md](../dependencies.md); core never imports this package. Imports: `errors`,
`io`, `path/filepath`, `regexp`, `runtime`, `strconv`, `strings`, `time` and Zerolog.

```go
const modulePath = "example.com/app/" // go.mod's module path; a stack keeps only its frames

var (
    receiverMarks = strings.NewReplacer("(*", "", ")", "")
    funcLiteral   = regexp.MustCompile(`\.func\d`) // Go names function literals F.func1, F.func1.2
)

// New sets Zerolog's globals, so call it once, at startup.
func New(out io.Writer) zerolog.Logger {
    zerolog.TimeFieldFormat = "2006-01-02T15:04:05.000Z07:00"
    zerolog.TimestampFunc = func() time.Time { return time.Now().In(location) }
    zerolog.CallerMarshalFunc = func(pc uintptr, file string, line int) string {
        return frameName(runtime.FuncForPC(pc).Name(), file, line)
    }
    zerolog.ErrorStackMarshaler = marshalStack
    w := zerolog.SyncWriter(NewOrderedWriter(out))
    return zerolog.New(w).With().Timestamp().Caller().Logger()
}

// frameName gives "user.go:40 UserService.CreateUser", with no directory or package. A function
// literal takes the name of the function declaring it, even when that function is inlined.
func frameName(function, file string, line int) string {
    name := strings.ReplaceAll(function[strings.LastIndexByte(function, '/')+1:], "[...]", "")
    name = name[strings.IndexByte(name, '.')+1:]
    if loc := funcLiteral.FindStringIndex(name); loc != nil {
        parts := strings.Split(name[:loc[0]], ".")
        name = parts[len(parts)-1]
        if len(parts) > 1 && strings.HasPrefix(parts[len(parts)-2], "(") {
            name = parts[len(parts)-2] + "." + name
        }
    }
    return filepath.Base(file) + ":" + strconv.Itoa(line) + " " + receiverMarks.Replace(name)
}

// marshalStack returns this module's frames from where err was made, or nil for no "stack" key.
func marshalStack(err error) any {
    var traced interface{ Stack() []uintptr }
    if !errors.As(err, &traced) {
        return nil
    }
    frames := runtime.CallersFrames(traced.Stack())
    var lines []string
    for {
        frame, more := frames.Next()
        if strings.HasPrefix(frame.Function, modulePath) {
            lines = append(lines, frameName(frame.Function, frame.File, frame.Line))
        }
        if !more {
            break
        }
    }
    if len(lines) == 0 {
        return nil
    }
    return strings.Join(lines, "\n")
}
```

`NewOrderedWriter` in `ordered_writer.go` is the project's own code; only its result is fixed.
Zerolog writes `level` first, `stack` before `error`, then `time`, `caller` and `message` last, so
the writer rewrites each record into logging.md's key order, other details in call order. A record
with an object or array value or a repeated key is not written: the writer returns an error, which
Zerolog prints to stderr. A logging helper adds its frame with `CallerSkipFrame(1)` on each event
and never changes a Zerolog global while records are written.

Details are typed scalar calls, as in this CLI run's failure record, wrapped for width:

```go
zerolog.Ctx(ctx).Error().Err(err).Int("row", row).Msg("user import failed")
```

```json
{"time":"2026-11-16T21:05:10.041+09:00","level":"error","transaction_id":"20261116210509880Rt4cZ",
 "message":"user import failed","caller":"import.go:58 ImportUsers","error":"invalid_user","row":17}
```

Wrong, as the helper changes a global that every concurrent record reads:

```go
func logFailure(log zerolog.Logger, message string) {
    zerolog.CallerSkipFrameCount = 3
    log.Error().Msg(message)
}
```

## Related files

- [logging.md](../logging.md): keys, `caller` and `stack`; [errors.md](../errors.md): `Stack()`.
- [http-middleware.md](http-middleware.md), Chi and Zerolog: the access record with `Stack()`.
- [testing.md](../testing.md): checks of key order, `caller` and `stack`.
