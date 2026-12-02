class_name PlayerAvatar
extends Node2D
## Visual for any player: an original placeholder figure plus a name tag.

const RACE_COLORS: Array[Color] = [Color("8a8f98"), Color("4fa3ff"), Color("5fd38d"), Color("ff7a59")]
const RADIUS: float = 18.0

var entity_id: int = 0
var race: int = 0
var display_name: String = ""


func configure(id: int, name_text: String, race_value: int, pos: Vector2i) -> void:
	entity_id = id
	display_name = name_text
	race = race_value
	position = Vector2(pos)
	var label: Label = Label.new()
	label.text = name_text
	label.position = Vector2(-60, -RADIUS * 2.0 - 22.0)
	label.size = Vector2(120, 20)
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.add_theme_font_size_override("font_size", 14)
	add_child(label)


func _draw() -> void:
	var color: Color = RACE_COLORS[clampi(race, 0, RACE_COLORS.size() - 1)]
	draw_circle(Vector2(0, -RADIUS), RADIUS, color)
	draw_circle(Vector2(0, -RADIUS), RADIUS, Color(0, 0, 0, 0.6), false, 2.0)
	draw_line(Vector2(-RADIUS, 0), Vector2(RADIUS, 0), Color(0, 0, 0, 0.35), 4.0)
