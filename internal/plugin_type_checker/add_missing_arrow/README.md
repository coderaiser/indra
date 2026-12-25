# add-missing-arrow

> Add the missing arrow before the type

## ❌ Example of incorrect code

```go
CreateTypeChecker("+: Ident")
```

## ✅ Example of correct code

```go
CreateTypeChecker("+: -> Ident")
```
