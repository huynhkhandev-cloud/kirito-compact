class_name TestCase
extends RefCounted
## Minimal assertion base for the headless test runner (tests/run_tests.gd).

var failures: PackedStringArray = PackedStringArray()


func assert_eq(actual: Variant, expected: Variant, message: String = "") -> void:
	if actual != expected:
		failures.append("%s: expected %s, got %s" % [message, str(expected), str(actual)])


func assert_true(condition: bool, message: String) -> void:
	if not condition:
		failures.append(message)


## Absolute path to a file under the repository's data/ folder.
func data_path(relative: String) -> String:
	return ProjectSettings.globalize_path("res://").path_join("../data").path_join(relative).simplify_path()
