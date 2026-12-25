# remove-useless-arrow

> Remove a duplicate arrow

## ❌ Example of incorrect code

```go
CreateTypeChecker("+: -> -> Ident")
```

## ✅ Example of correct code

```go
CreateTypeChecker("+: -> Ident")
```
