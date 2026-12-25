# remove-useless-spaces

> Remove useless spaces in a checker

## ❌ Example of incorrect code

```go
CreateTypeChecker("+ : ->  Ident")
```

## ✅ Example of correct code

```go
CreateTypeChecker("+: -> Ident")
```
