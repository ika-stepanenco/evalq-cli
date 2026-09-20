# evalq-cli

A small Go CLI that stores evaluation jobs in a JSON queue, orders them by priority, and reports completed throughput.

```
go run . add cases.ini --prio 5
```

The queue lives in `evalq.json` by default. Set `EVALQ_STORE` or pass `--store` to use another path. Other commands are `list`, `next`, `done <id>`, and `report`.

Case files use INI-style sections; each section becomes a job and an optional `command=` key is stored with it.
