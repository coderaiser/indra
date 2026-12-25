# remove-useless-path

> Avoid a useless 'path' in a selector

## ❌ Example of incorrect code

```go
CreateTypeChecker(Checks{{"+: path.parentPath -> +"}})
```

## ✅ Example of correct code

```go
CreateTypeChecker(Checks{{"+: parentPath -> +"}})
```
