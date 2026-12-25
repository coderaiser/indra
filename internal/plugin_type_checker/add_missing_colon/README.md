# add-missing-colon

> Add the missing colon after the sign

## ❌ Example of incorrect code

```go
CreateTypeChecker(Checks{{"+ -> Ident"}})
```

## ✅ Example of correct code

```go
CreateTypeChecker(Checks{{"+: -> Ident"}})
```
