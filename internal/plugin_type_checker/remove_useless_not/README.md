# remove-useless-not

> Avoid a useless '!'

## ❌ Example of incorrect code

```go
CreateTypeChecker(Checks{{"+: -> !+"}})
```

## ✅ Example of correct code

```go
CreateTypeChecker(Checks{{"+: -> -"}})
```
