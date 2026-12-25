# remove-useless-success

> Merge the last fail with a success that follows it

## ❌ Example of incorrect code

```go
CreateTypeChecker("-: -> !Ident", "+: -> +")
```

## ✅ Example of correct code

```go
CreateTypeChecker("+: -> Ident")
```
