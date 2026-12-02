class_name RemotePlayer
extends PlayerAvatar
## Another player, rendered slightly in the past and interpolated for smoothness.

const RENDER_DELAY_MS: int = 100

var _buffer: InterpolationBuffer = InterpolationBuffer.new()


func configure(id: int, name_text: String, race_value: int, pos: Vector2i) -> void:
	super.configure(id, name_text, race_value, pos)
	_buffer.push(Time.get_ticks_msec(), Vector2(pos))


func push_state(pos: Vector2i) -> void:
	_buffer.push(Time.get_ticks_msec(), Vector2(pos))


func _process(_delta: float) -> void:
	if not _buffer.is_empty():
		position = _buffer.sample(Time.get_ticks_msec() - RENDER_DELAY_MS)
