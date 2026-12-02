extends Control
## Login / register screen. On success it enters the world and swaps in the world scene.

const Proto = preload("res://core/net/protocol.gd")
const WorldScene: PackedScene = preload("res://features/world/world.tscn")
const CONNECT_TIMEOUT_S: float = 5.0

var _server: LineEdit
var _username: LineEdit
var _password: LineEdit
var _character: LineEdit
var _race: OptionButton
var _status: Label
var _login: Button
var _register: Button
var _authenticated: bool = false
var _connecting: bool = false


func _ready() -> void:
	_build_ui()
	Net.auth_succeeded.connect(_on_auth_succeeded)
	Net.world_entered.connect(_on_world_entered)
	Net.server_error.connect(_on_server_error)
	Net.disconnected.connect(_on_disconnected)


func _build_ui() -> void:
	set_anchors_preset(Control.PRESET_FULL_RECT)
	var bg: ColorRect = ColorRect.new()
	bg.color = Color("12141c")
	bg.set_anchors_preset(Control.PRESET_FULL_RECT)
	add_child(bg)

	var center: CenterContainer = CenterContainer.new()
	center.set_anchors_preset(Control.PRESET_FULL_RECT)
	add_child(center)
	var box: VBoxContainer = VBoxContainer.new()
	box.custom_minimum_size = Vector2(360, 0)
	box.add_theme_constant_override("separation", 10)
	center.add_child(box)

	var title: Label = Label.new()
	title.text = "KIRITO"
	title.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	title.add_theme_font_size_override("font_size", 40)
	title.add_theme_color_override("font_color", Color("f2b33d"))
	box.add_child(title)

	_server = _field(box, "Server", AppConfig.server_url())
	_server.editable = not OS.has_feature("web")
	_username = _field(box, "Username (a-z, 0-9, _)", "")
	_password = _field(box, "Password (8+ characters)", "")
	_password.secret = true
	_character = _field(box, "Character name (register only)", "")
	_race = OptionButton.new()
	for race: String in ["Human", "Sage", "Warrior"]:
		_race.add_item(race)
	box.add_child(_race)

	var row: HBoxContainer = HBoxContainer.new()
	row.add_theme_constant_override("separation", 10)
	box.add_child(row)
	_login = _button(row, "Log in", _on_login_pressed)
	_register = _button(row, "Register", _on_register_pressed)

	_status = Label.new()
	_status.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_status.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	box.add_child(_status)


func _field(parent: Container, placeholder: String, value: String) -> LineEdit:
	var edit: LineEdit = LineEdit.new()
	edit.placeholder_text = placeholder
	edit.text = value
	edit.custom_minimum_size = Vector2(0, 40)
	parent.add_child(edit)
	return edit


func _button(parent: Container, text: String, handler: Callable) -> Button:
	var b: Button = Button.new()
	b.text = text
	b.custom_minimum_size = Vector2(0, 44)
	b.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	b.pressed.connect(handler)
	parent.add_child(b)
	return b


func _on_login_pressed() -> void:
	if _authenticated:
		_set_busy(true, "Entering world...")
		Net.send_enter_world()
		return
	if not _validate(false):
		return
	if await _ensure_connected():
		Net.send_login(_username.text.strip_edges(), _password.text)


func _on_register_pressed() -> void:
	if _authenticated:
		_set_busy(true, "Signing out...")
		Net.close()
		return
	if not _validate(true):
		return
	if await _ensure_connected():
		Net.send_register(_username.text.strip_edges(), _password.text, _character.text.strip_edges(), _race.selected + 1)


## Mirrors the server rules for fast feedback; the server stays authoritative.
func _validate(registering: bool) -> bool:
	var user_re: RegEx = RegEx.create_from_string("^[a-z0-9_]{3,16}$")
	if user_re.search(_username.text.strip_edges().to_lower()) == null:
		return _fail("Username must be 3-16 characters: a-z, 0-9 or _")
	if _password.text.length() < 8 or _password.text.length() > 128:
		return _fail("Password must be 8-128 characters")
	if registering and RegEx.create_from_string("^[A-Za-z0-9]{3,12}$").search(_character.text.strip_edges()) == null:
		return _fail("Character name must be 3-12 letters or digits")
	return true


func _ensure_connected() -> bool:
	var url: String = _server.text.strip_edges()
	if Net.is_open_for(url):
		_set_busy(true, "Signing in...")
		return true
	AppConfig.save_server_url(url)
	_set_busy(true, "Connecting to %s ..." % url)
	if Net.connect_to_server(url) != OK:
		return _fail("Invalid server address")
	_connecting = true
	var timer: SceneTreeTimer = get_tree().create_timer(CONNECT_TIMEOUT_S)
	while Net.is_connecting() and timer.time_left > 0.0:
		await get_tree().process_frame
	_connecting = false
	if not Net.is_open_for(url):
		Net.close()
		return _fail("Could not reach the server")
	return true


func _on_auth_succeeded(character_name: String) -> void:
	_authenticated = true
	_set_busy(true, "Welcome, %s. Entering world..." % character_name)
	Net.send_enter_world()


func _on_world_entered(snapshot: Proto.WorldSnapshot) -> void:
	var world: Node = WorldScene.instantiate()
	world.call("setup", snapshot)
	var tree: SceneTree = get_tree()
	tree.root.add_child(world)
	tree.current_scene = world
	queue_free()


func _on_server_error(_code: int, detail: String) -> void:
	_fail(detail)


func _on_disconnected(reason: String) -> void:
	_authenticated = false
	if not _connecting:
		_fail("Disconnected: %s" % reason)


func _fail(message: String) -> bool:
	_set_busy(false, message)
	return false


func _set_busy(busy: bool, message: String) -> void:
	_status.text = message
	_login.text = "Enter world" if _authenticated else "Log in"
	_register.text = "Sign out" if _authenticated else "Register"
	_login.disabled = busy
	_register.disabled = busy
	var editable: bool = not busy and not _authenticated
	_server.editable = editable and not OS.has_feature("web")
	_username.editable = editable
	_password.editable = editable
	_character.editable = editable
	_race.disabled = not editable
