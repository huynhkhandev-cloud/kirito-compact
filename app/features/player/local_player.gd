class_name LocalPlayer
extends PlayerAvatar
## The player's own character: reads input, predicts movement with the same
## rules as the server, and corrects towards the authoritative position.

## Error above which the prediction snaps to the server position while moving.
const SNAP_DISTANCE: float = 48.0
const VISUAL_SMOOTHING: float = 20.0
## Minimum gap between MoveInput messages (server allows 60 msgs/s per connection).
const SEND_INTERVAL_MS: int = 50
const RETRY_INTERVAL_MS: int = 250

var map_size: Vector2i = Vector2i.ZERO
## Optional extra input source (virtual joystick); returns a -1..1 vector.
var touch_input: Callable = Callable()

var _predicted: Vector2i = Vector2i.ZERO
var _dir: Vector2i = Vector2i.ZERO
var _input_seq: int = 0
var _acked_seq: int = 0
var _accum_ms: float = 0.0
var _last_send_ms: int = -SEND_INTERVAL_MS
var _sent_dir: Vector2i = Vector2i.ZERO


func configure(id: int, name_text: String, race_value: int, pos: Vector2i) -> void:
	super.configure(id, name_text, race_value, pos)
	_predicted = pos


func _physics_process(delta: float) -> void:
	_read_input()
	_accum_ms += delta * 1000.0
	while _accum_ms >= Movement.TICK_MS:
		_accum_ms -= Movement.TICK_MS
		_predicted = Movement.step(_predicted, _sent_dir, Movement.DEFAULT_SPEED, Movement.TICK_MS, map_size)
	position = position.lerp(Vector2(_predicted), clampf(delta * VISUAL_SMOOTHING, 0.0, 1.0))


func _read_input() -> void:
	var v: Vector2 = Input.get_vector("move_left", "move_right", "move_up", "move_down")
	if touch_input.is_valid():
		var t: Vector2 = touch_input.call()
		if t.length() > v.length():
			v = t
	_dir = Movement.dir_from_input(v)
	_flush_input()


## A rejected or unsent intent keeps its sequence until the server acknowledges
## it or the player changes direction. This includes the final stop.
func _flush_input() -> void:
	var now: int = Time.get_ticks_msec()
	var elapsed: int = now - _last_send_ms
	if _dir != _sent_dir:
		if elapsed < SEND_INTERVAL_MS:
			return
		_sent_dir = _dir
		_input_seq += 1
	elif _acked_seq >= _input_seq or elapsed < RETRY_INTERVAL_MS:
		return
	_last_send_ms = now
	Net.send_move(_input_seq, _sent_dir)


## Called with every server update of this entity.
func reconcile(server_pos: Vector2i, last_input_seq: int) -> void:
	_acked_seq = maxi(_acked_seq, last_input_seq)
	var idle_and_acked: bool = _dir == Vector2i.ZERO and _sent_dir == Vector2i.ZERO and _acked_seq >= _input_seq
	if idle_and_acked or Vector2(server_pos).distance_to(Vector2(_predicted)) > SNAP_DISTANCE:
		_predicted = server_pos


func predicted_position() -> Vector2i:
	return _predicted
