# apply

> Apply type checker to a function

## Example

### ❌ Incorrect

```go
func isCallOfIdent(path Path) bool {
    call, ok := path.Node.(*ast.CallExpr)
    if !ok {
        return false
    }
    return isIdent(call.Fun)
}
```

### ✅ Correct

```go
var isCallOfIdent = CreateTypeChecker(Checks{
    {"-: -> !CallExpr"},
    {"+: Fun", isIdent},
})
```

## Configuration

```toml
[match]
"*.go" = { "type-checker/apply" = "off" }
```
