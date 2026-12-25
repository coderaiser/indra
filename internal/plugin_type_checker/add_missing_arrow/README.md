# add-missing-arrow

> Add the missing arrow before the type

## ❌ Example of incorrect code

```go
CreateTypeChecker(Checks{{"+: Ident"}})
```

## ✅ Example of correct code

```go
CreateTypeChecker(Checks{{"+: -> Ident"}})
```
