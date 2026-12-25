# remove-useless-path

> Avoid a useless 'path' in a selector

## ❌ Example of incorrect code

```go
CreateTypeChecker("+: path.parentPath -> +")
```

## ✅ Example of correct code

```go
CreateTypeChecker("+: parentPath -> +")
```
