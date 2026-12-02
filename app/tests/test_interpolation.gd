extends TestCase


func test_empty_buffer() -> void:
	var b: InterpolationBuffer = InterpolationBuffer.new()
	assert_true(b.is_empty(), "new buffer should be empty")
	assert_eq(b.sample(100), Vector2.ZERO, "empty sample")


func test_interpolates_and_clamps() -> void:
	var b: InterpolationBuffer = InterpolationBuffer.new()
	b.push(100, Vector2(0, 0))
	b.push(200, Vector2(100, 50))
	b.push(150, Vector2(999, 999))  # out of order: ignored
	assert_eq(b.sample(50), Vector2(0, 0), "before first")
	assert_eq(b.sample(150), Vector2(50, 25), "midpoint")
	assert_eq(b.sample(500), Vector2(100, 50), "after last")


func test_bounded_size() -> void:
	var b: InterpolationBuffer = InterpolationBuffer.new()
	for i: int in range(InterpolationBuffer.MAX_SAMPLES + 10):
		b.push(i, Vector2(i, 0))
	assert_eq(b.sample(0), Vector2(10, 0), "oldest samples dropped")


func test_last_packet_in_same_millisecond_wins() -> void:
	var b: InterpolationBuffer = InterpolationBuffer.new()
	b.push(100, Vector2.ZERO)
	b.push(200, Vector2(30, 30))
	b.push(200, Vector2(50, 30))
	assert_eq(b.sample(150), Vector2(25, 15), "interpolates towards latest update")
	assert_eq(b.sample(500), Vector2(50, 30), "resting position")
