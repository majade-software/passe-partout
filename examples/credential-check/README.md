# Credential check

This disposable project deliberately writes a **known fake value** to both output streams. The integration test builds this consumer, `pp`, and a synthetic `pass-cli`, then invokes the real `pp run`. No login or installed provider is needed. From the repository root:

```sh
go test -count=1 -v ./cmd/pp -run TestProtonDiscovery/run
```

The consumer checks that the selected value reached `APP_KEY` and inherited provider tokens did not reach it. The test checks that the caller sees neither stream. Use only the synthetic fixture with this example.
