extends TestCase


func test_shared_vectors() -> void:
	var raw: String = FileAccess.get_file_as_string(data_path("test_vectors/movement.json"))
	var vectors: Variant = JSON.parse_string(raw)
	assert_true(vectors is Array and not (vectors as Array).is_empty(), "movement.json missing or empty")
	if not vectors is Array:
		return
	for v: Dictionary in vectors:
		var dir: Vector2i = Vector2i(int(v["dir"][0]), int(v["dir"][1]))
		var want: Vector2i = Vector2i(int(v["want"][0]), int(v["want"][1]))
		var got: Vector2i = Movement.displacement(dir, int(v["speed"]), int(v["dt_ms"]))
		assert_eq(got, want, "dir=%s speed=%d dt=%d" % [dir, int(v["speed"]), int(v["dt_ms"])])


func test_step_clamps_to_map() -> void:
	var got: Vector2i = Movement.step(Vector2i(995, 10), Vector2i(127, -127), 240, 50, Vector2i(1000, 500))
	assert_eq(got, Vector2i(1000, 2), "step clamp")


func test_dir_from_input() -> void:
	assert_eq(Movement.dir_from_input(Vector2(1, -1)), Vector2i(127, -127), "full input")
	assert_eq(Movement.dir_from_input(Vector2(0.5, 0)), Vector2i(64, 0), "half input")
	assert_eq(Movement.dir_from_input(Vector2.ZERO), Vector2i.ZERO, "no input")
