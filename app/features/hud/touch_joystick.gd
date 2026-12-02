class_name TouchJoystick
extends Control
## On-screen joystick for touch devices. value() returns a -1..1 vector.

const RADIUS: float = 80.0
const KNOB_RADIUS: float = 34.0

var _touch_index: int = -1
var _knob: Vector2 = Vector2.ZERO


func _ready() -> void:
	custom_minimum_size = Vector2(RADIUS, RADIUS) * 2.0
	size = custom_minimum_size
	set_anchors_preset(Control.PRESET_BOTTOM_LEFT)
	offset_left = 40.0
	offset_right = 40.0 + size.x
	offset_top = -40.0 - custom_minimum_size.y
	offset_bottom = -40.0
	mouse_filter = Control.MOUSE_FILTER_STOP


func value() -> Vector2:
	return _knob / RADIUS


func _gui_input(event: InputEvent) -> void:
	var center: Vector2 = size / 2.0
	if event is InputEventScreenTouch:
		var touch: InputEventScreenTouch = event
		if touch.pressed and _touch_index == -1:
			_touch_index = touch.index
			_update_knob(touch.position - center)
		elif not touch.pressed and touch.index == _touch_index:
			_touch_index = -1
			_update_knob(Vector2.ZERO)
	elif event is InputEventScreenDrag:
		var drag: InputEventScreenDrag = event
		if drag.index == _touch_index:
			_update_knob(drag.position - center)


func _update_knob(offset: Vector2) -> void:
	_knob = offset.limit_length(RADIUS)
	queue_redraw()


func _draw() -> void:
	var center: Vector2 = size / 2.0
	draw_circle(center, RADIUS, Color(1, 1, 1, 0.12))
	draw_circle(center, RADIUS, Color(1, 1, 1, 0.35), false, 2.0)
	draw_circle(center + _knob, KNOB_RADIUS, Color(1, 1, 1, 0.45))
