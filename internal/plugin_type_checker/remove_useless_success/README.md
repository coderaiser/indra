# remove-useless-success

> Merge the last fail with a success that follows it

## ❌ Example of incorrect code

```go
CreateTypeChecker(Checks{{"-: -> !Ident"}, {"+: -> +"}})
```

## ✅ Example of correct code

```go
CreateTypeChecker(Checks{{"+: -> Ident"}})
```
