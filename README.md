# 🐘 Indra

<img width="500" height="320" alt="image" src="https://github.com/user-attachments/assets/b3fb1227-99c1-46bf-84d0-bb59c9c9f858" />


🐘**Indra** is a Go port of 🐊[**Putout**](https://github.com/coderaiser/putout) —
a pluggable, configurable linter and code transformer for Go.

## 🚚 Install

Install 🐘**Indra** with [palabra](https://github.com/coderaiser/palabra):

```
palabra i indra
```

Or go:

```sh
go install coderaiser/indra/cmd/indra@latest
```

## 🎙 Usage

```sh
indra .        # report issues
indra --fix .  # fix issues
```

## 🏛 Architecture

    Source
        │
        ▼
    engine_parser      — parse Go source into *ast.File
        │
        ▼
    engine_runner      — run plugins (Match → Replace, Traverse)
        │
        ▼
    engine_printer     — print *ast.File back to []byte
        │
        ▼
    engine_processor   — orchestrate parser/runner/printer per file type
        │
        ▼
    engine_loader      — resolve .indra.toml chain → Options

## ⚙️ Configuration

Create `.indra.toml` in your project root:

    rulesdir = ["rules"]
    plugins    = ["tape", "remove-unused-import", "remove-unused-variable"]

    [rules]
    "tape/remove-skip" = "off"

    [match]
    "*_integration_test.go" = { "tape/add-t-end" = "off" }

`indra` uses the nearest `.indra.toml` of the current directory and its parents.
An unknown key or a syntax error stops the run with exit code `12`.
`ignore = ["gen/**"]` skips files.
With `--no-config` only the rules of `--plugins` and `--transform` run.
`INDRA_CONFIG_FILE=ci.toml` adds the config from `ci.toml`, with or without `--no-config`.
A `[match]` pattern with `/` matches the path relative to the config, other patterns match the file name.
A rule table can have `exclude` with node types and patterns.

A file `rules/use-qux.toml` in a `rulesdir` adds the rule `use-qux`:

    report = "use qux"
    exclude = ["CaseClause"]

    [replace]
    "bar(__a)" = "qux(__a)"

## 🚦 Exit codes

| Code | Meaning |
| --- | --- |
| 0 | no errors |
| 1 | errors found |
| 2 | fixed files cannot be staged |
| 3 | no files found |
| 5 | unknown formatter |
| 6 | stopped |
| 7 | invalid option |
| 10 | ruler used with `--fix` |
| 11 | ruler used without files |
| 12 | invalid config |
| 13 | unhandled error |
| 14 | cannot lint staged files |
| 15 | interactive mode canceled |

## 🏟 Plugins

### tape

Rules for [go-tape](https://github.com/coderaiser/go-tape) test files.
The group is off by default and `[match]` turns it on for `*_test.go`.


| Rule | README | Description |
|---|---|---|
| `tape/remove-skip` | [📖](internal/plugin_tape/remove_skip/README.md) | remove Test.Skip call |
| `tape/remove-only` | [📖](internal/plugin_tape/remove_only/README.md) | Remove "Test.Only" |
| `tape/remove-default-messages` | [📖](internal/plugin_tape/remove_default_messages/README.md) | Avoid passing default messages to operators |
| `tape/remove-useless-t-end` | [📖](internal/plugin_tape/remove_useless_t_end/README.md) | Avoid useless "t.End()" |
| `tape/switch-expected-with-result` | [📖](internal/plugin_tape/switch_expected_with_result/README.md) | "result" should be before "expected" |
| `tape/add-t-end` | [📖](internal/plugin_tape/add_t_end/README.md) | tape: missing t.End() |
| `tape/apply-assertions-order` | [📖](internal/plugin_tape/apply_assertions_order/README.md) | Apply assertions order |
| `tape/convert-deep-equal-to-equal` | [📖](internal/plugin_tape/convert_deep_equal_to_equal/README.md) | Use Equal() when comparing primitives |
| `tape/apply-dedent` | [📖](internal/plugin_tape/apply_dedent/README.md) | apply dedent |
| `tape/convert-equal-to-deep-equal` | [📖](internal/plugin_tape/convert_equal_to_deep_equal/README.md) | Equal: use DeepEqual for slices |
| `tape/convert-equal-to-ok` | [📖](internal/plugin_tape/convert_equal_to_ok/README.md) | convert Equal(x, true) to Ok(x) |
| `tape/convert-equal-to-not-ok` | [📖](internal/plugin_tape/convert_equal_to_not_ok/README.md) | convert Equal(x, nil/false) to NotOk(x) |
| `tape/convert-ok-to-not-ok` | [📖](internal/plugin_tape/convert_ok_to_not_ok/README.md) | convert Ok to NotOk |
| `tape/extract-result-from-assertion` | [📖](internal/plugin_tape/extract_result_from_assertion/README.md) | extract inline expression from assertion |
| `tape/remove-useless-prefix` | [📖](internal/plugin_tape/remove_useless_prefix/README.md) | remove useless tape prefix |
| `tape/remove-useless-condition` | [📖](internal/plugin_tape/remove_useless_condition/README.md) | remove useless condition |
| `tape/convert-no-error-to-not-ok` | [📖](internal/plugin_tape/convert_no_error_to_not_ok/README.md) | convert NoError(err) to NotOk(err) |

### conditions


| Rule | README | Description |
|---|---|---|
| `conditions/remove-useless-comments` | [📖](internal/plugin_conditions/remove_useless_comments/README.md) | remove useless comments |
| `conditions/convert-switch-to-if` | [📖](internal/plugin_conditions/convert_switch_to_if/README.md) | use 'if' instead of 'switch' |
| `conditions/remove-boolean` | [📖](internal/plugin_conditions/remove_boolean/README.md) | remove boolean |
| `conditions/reverse-condition` | [📖](internal/plugin_conditions/reverse_condition/README.md) | reverse condition |
| `conditions/remove-useless-else` | [📖](internal/plugin_conditions/remove_useless_else/README.md) | remove useless else |
| `conditions/merge-if-statements` | [📖](internal/plugin_conditions/merge_if_statements/README.md) | merge if statements |
| `conditions/merge-if-with-else` | [📖](internal/plugin_conditions/merge_if_with_else/README.md) | merge if with else |
| `conditions/apply-early-return` | [📖](internal/plugin_conditions/apply_early_return/README.md) | apply early return |
| `conditions/simplify` | [📖](internal/plugin_conditions/simplify/README.md) | simplify condition |
| `conditions/apply-comparison-order` | [📖](internal/plugin_conditions/apply_comparison_order/README.md) | put the constant on the right of a comparison |
| `conditions/remove-constant` | [📖](internal/plugin_conditions/remove_constant/README.md) | remove constant condition |
| `conditions/remove-zero` | [📖](internal/plugin_conditions/remove_zero/README.md) | remove useless zero |
| `conditions/convert-comparison-to-boolean` | [📖](internal/plugin_conditions/convert_comparison_to_boolean/README.md) | convert comparison to boolean |
| `conditions/evaluate` | [📖](internal/plugin_conditions/evaluate/README.md) | evaluate constant condition |
| `conditions/remove-same-values-condition` | [📖](internal/plugin_conditions/remove_same_values_condition/README.md) | remove condition that checks the assigned value |
| `conditions/remove-useless-loop-condition` | [📖](internal/plugin_conditions/remove_useless_loop_condition/README.md) | remove useless loop condition |

### variables


| Rule | README | Description |
|---|---|---|
| `variables/remove-useless` | [📖](internal/plugin_variables/remove_useless/README.md) | remove useless variable |
| `variables/remove-useless-duplicates` | [📖](internal/plugin_variables/remove_useless_duplicates/README.md) | remove duplicate assignment |
| `variables/reuse-duplicate-init` | [📖](internal/plugin_variables/reuse_duplicate_init/README.md) | reuse the variable with the same value |
| `variables/remove-useless-rename` | [📖](internal/plugin_variables/remove_useless_rename/README.md) | remove useless import rename |

### return


| Rule | README | Description |
|---|---|---|
| `return/simplify-boolean` | [📖](internal/plugin_returns/simplify_boolean/README.md) | return the condition |
| `return/remove-useless` | [📖](internal/plugin_returns/remove_useless/README.md) | remove useless return |
| `return/apply-early` | [📖](internal/plugin_returns/apply_early/README.md) | return early instead of assigning in both branches |

### loops


| Rule | README | Description |
|---|---|---|
| `loops/convert-for-length-to-range` | [📖](internal/plugin_loops/convert_for_length_to_range/README.md) | use range over the collection |
| `loops/apply-for-n` | [📖](internal/plugin_loops/apply_for_n/README.md) | use range over an integer |
| `loops/convert-from-while` | [📖](internal/plugin_loops/convert_from_while/README.md) | move the counter into the for statement |
| `loops/remove-useless-continue` | [📖](internal/plugin_loops/remove_useless_continue/README.md) | remove useless continue |

### code


| Rule | README | Description |
|---|---|---|
| `code/remove-unreachable-code` | [📖](internal/plugin_code/remove_unreachable_code/README.md) | remove unreachable code |
| `code/merge-duplicate-functions` | [📖](internal/plugin_code/merge_duplicate_functions/README.md) | merge duplicate functions |
| `code/remove-debugger` | [📖](internal/plugin_code/remove_debugger/README.md) | remove debug output |

### math


| Rule | README | Description |
|---|---|---|
| `math/apply-compound-assignment` | [📖](internal/plugin_math/apply_compound_assignment/README.md) | use compound assignment |

### errors


| Rule | README | Description |
|---|---|---|
| `errors/apply-cause` | [📖](internal/plugin_errors/apply_cause/README.md) | wrap the error with %w |

### declare


| Rule | README | Description |
|---|---|---|
| `declare/add-missing-import` | [📖](internal/plugin_declare/add_missing_import/README.md) | add missing import |

### type-checker


| Rule | README | Description |
|---|---|---|
| `type-checker/convert-to-create-type-checker` | [📖](internal/plugin_type_checker/convert_to_create_type_checker/README.md) | use CreateTypeChecker |
| `type-checker/add-missing-arrow` | [📖](internal/plugin_type_checker/add_missing_arrow/README.md) | add the missing arrow before the type |
| `type-checker/add-missing-colon` | [📖](internal/plugin_type_checker/add_missing_colon/README.md) | add the missing colon after the sign |
| `type-checker/add-missing-spaces` | [📖](internal/plugin_type_checker/add_missing_spaces/README.md) | add missing spaces in a checker |
| `type-checker/check-if-success-possible` | [📖](internal/plugin_type_checker/check_if_success_possible/README.md) | report a checker that always fails |
| `type-checker/check-type-passed` | [📖](internal/plugin_type_checker/check_type_passed/README.md) | report a type that go/ast does not have |
| `type-checker/remove-trailing-spaces` | [📖](internal/plugin_type_checker/remove_trailing_spaces/README.md) | avoid trailing spaces in a checker |
| `type-checker/remove-useless-arrow` | [📖](internal/plugin_type_checker/remove_useless_arrow/README.md) | remove a duplicate arrow |
| `type-checker/remove-useless-not` | [📖](internal/plugin_type_checker/remove_useless_not/README.md) | avoid a useless '!' |
| `type-checker/remove-useless-path` | [📖](internal/plugin_type_checker/remove_useless_path/README.md) | avoid a useless 'path' in a selector |
| `type-checker/remove-useless-spaces` | [📖](internal/plugin_type_checker/remove_useless_spaces/README.md) | remove useless spaces in a checker |
| `type-checker/apply` | [📖](internal/plugin_type_checker/apply/README.md) | apply type checker to a function |
| `type-checker/remove-useless-success` | [📖](internal/plugin_type_checker/remove_useless_success/README.md) | merge the last fail with a success that follows it |
| `type-checker/remove-useless-colon` | [📖](internal/plugin_type_checker/remove_useless_colon/README.md) | remove useless colon of type checker |
| `type-checker/merge-tuples` | [📖](internal/plugin_type_checker/merge_tuples/README.md) | merge tuple of type checker |
| `type-checker/reverse-comparison` | [📖](internal/plugin_type_checker/reverse_comparison/README.md) | reverse negated comparison |
| `type-checker/convert-arrow-to-checker` | [📖](internal/plugin_type_checker/convert_arrow_to_checker/README.md) | convert function literal to checker |

### indra

Rules for indra plugin code.


| Rule | README | Description |
|---|---|---|
| `indra/remove-useless-match` | [📖](internal/plugin_indra/remove_useless_match/README.md) | remove useless Match |
| `indra/apply-exports-order` | [📖](internal/plugin_indra/apply_exports_order/README.md) | Apply exports order |
| `indra/convert-for-to-create-test` | [📖](internal/plugin_indra/convert_for_to_create/README.md) | convert indratest.For to CreateTest |
| `indra/replace-test-message` | [📖](internal/plugin_indra/replace_test_message/README.md) | replace test message |
| `indra/apply-fixture-name-to-message` | [📖](internal/plugin_indra/apply_fixture_name_to_message/README.md) | apply fixture name to message |
| `indra/convert-inspect-to-traverse` | [📖](internal/plugin_indra/convert_inspect_to_traverse/README.md) | convert ast.Inspect to path.Traverse |
| `indra/apply-compare` | [📖](internal/plugin_indra/apply_compare/README.md) | use Compare instead of GetTemplateValues != nil |
| `indra/apply-insert-before` | [📖](internal/plugin_indra/apply_insert_before/README.md) | use InsertBefore from operator |
| `indra/apply-insert-after` | [📖](internal/plugin_indra/apply_insert_after/README.md) | use InsertAfter from operator |
| `indra/apply-remove` | [📖](internal/plugin_indra/apply_remove/README.md) | use Remove from operator |
| `indra/apply-replace-with` | [📖](internal/plugin_indra/apply_replace_with/README.md) | use ReplaceWith from operator |

### package-json

Rules for `package.json`.


| Rule | README | Description |
|---|---|---|
| `package-json/rename-version` | [📖](internal/plugin_package_json/rename_version/README.md) | normalise version field |

### Single rules

| Rule | README | Description |
|---|---|---|
| `remove-unused-variables` | [📖](internal/plugin_remove_unused_variables/README.md) | Remove unused imports, variables, constants, private functions |

## 🍄 License

MIT
