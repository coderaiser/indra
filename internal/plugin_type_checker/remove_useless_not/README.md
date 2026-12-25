# remove-useless-not

> Avoid a useless '!'

## ❌ Example of incorrect code

```go
CreateTypeChecker("+: -> !+")
```

## ✅ Example of correct code

```go
CreateTypeChecker("+: -> -")
```
