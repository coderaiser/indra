# remove-trailing-spaces

> Avoid trailing spaces in a checker

## ❌ Example of incorrect code

```go
CreateTypeChecker(Checks{{"+: -> Ident "}})
```

## ✅ Example of correct code

```go
CreateTypeChecker(Checks{{"+: -> Ident"}})
```
