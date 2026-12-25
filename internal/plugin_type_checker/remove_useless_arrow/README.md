# remove-useless-arrow

> Remove a duplicate arrow

## ❌ Example of incorrect code

```go
CreateTypeChecker(Checks{{"+: -> -> Ident"}})
```

## ✅ Example of correct code

```go
CreateTypeChecker(Checks{{"+: -> Ident"}})
```
