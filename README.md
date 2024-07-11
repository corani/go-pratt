# go-pratt

Simple Pratt parser in Go. This is a simple implementation of the Pratt parser algorithm in Go. It
is based on the article by Vaughan R. Pratt, "Top Down Operator Precedence". The article can be
found [here](https://tdop.github.io/).

## Usage

```bash
go run . --expr "1+2*3"
```

## TODO

- [ ] Postfix expressions (e.g. `!`)
- [ ] Parentheses
