extends Node2D
## The map: spawns players from server events, routes deltas, owns camera and HUD.

const Proto = preload("res://core/net/protocol.gd")
const LoginScene: String = "res://features/auth/login_screen.tscn"
const PING_INTERVAL_S: float = 2.0
const GRID: int = 64

var _map_size: Vector2i = Vector2i(1280, 720)
var _self_id: int = 0
var _zone: int = 0
var _local: LocalPlayer
var _remotes: Dictionary[int, RemotePlayer] = {}
var _entities: Node2D
var _stats: Label
var _ping_ms: int = -1


## Must be called before the node enters the tree.
func setup(snapshot: Proto.WorldSnapshot) -> void:
	_map_size = Vector2i(snapshot.get_width(), snapshot.get_height())
	_self_id = snapshot.get_self_id()
	_zone = snapshot.get_zone()
	_entities = Node2D.new()
	_entities.y_sort_enabled = true
	add_child(_entities)
	for e: Proto.EntitySpawned in snapshot.get_entities():
		_spawn(e)


func _ready() -> void:
	_build_hud()
	Net.entity_spawned.connect(_spawn)
	Net.entity_despawned.connect(_despawn)
	Net.state_delta.connect(_on_delta)
	Net.pong_received.connect(func(rtt: int) -> void: _ping_ms = rtt)
	Net.disconnected.connect(_on_disconnected)
	var ping: Timer = Timer.new()
	ping.wait_time = PING_INTERVAL_S
	ping.autostart = true
	ping.timeout.connect(Net.send_ping)
	add_child(ping)


func _spawn(e: Proto.EntitySpawned) -> void:
	var id: int = e.get_id()
	var pos: Vector2i = Vector2i(e.get_x(), e.get_y())
	if id == _self_id:
		if _local != null:
			return
		_local = LocalPlayer.new()
		_local.map_size = _map_size
		_local.configure(id, e.get_name(), e.get_race(), pos)
		_entities.add_child(_local)
		_attach_camera(_local)
	elif not _remotes.has(id):
		var remote: RemotePlayer = RemotePlayer.new()
		remote.configure(id, e.get_name(), e.get_race(), pos)
		_remotes[id] = remote
		_entities.add_child(remote)


func _despawn(id: int) -> void:
	if _remotes.has(id):
		_remotes[id].queue_free()
		_remotes.erase(id)


func _on_delta(delta: Proto.StateDelta) -> void:
	for s: Proto.EntityState in delta.get_entities():
		var pos: Vector2i = Vector2i(s.get_x(), s.get_y())
		if s.get_id() == _self_id and _local != null:
			_local.reconcile(pos, delta.get_last_input_seq())
		elif _remotes.has(s.get_id()):
			_remotes[s.get_id()].push_state(pos)


func _attach_camera(target: Node2D) -> void:
	var cam: Camera2D = Camera2D.new()
	cam.position_smoothing_enabled = true
	cam.limit_left = 0
	cam.limit_top = 0
	cam.limit_right = _map_size.x
	cam.limit_bottom = _map_size.y
	target.add_child(cam)
	cam.make_current()


func _build_hud() -> void:
	var hud: CanvasLayer = CanvasLayer.new()
	add_child(hud)
	_stats = Label.new()
	_stats.position = Vector2(16, 12)
	_stats.add_theme_font_size_override("font_size", 14)
	hud.add_child(_stats)
	if DisplayServer.is_touchscreen_available():
		var stick: TouchJoystick = TouchJoystick.new()
		stick.set_anchors_preset(Control.PRESET_BOTTOM_LEFT)
		stick.position = Vector2(40, get_viewport_rect().size.y - 200.0)
		hud.add_child(stick)
		if _local != null:
			_local.touch_input = stick.value


func _process(_delta: float) -> void:
	var ping: String = "--" if _ping_ms < 0 else str(_ping_ms)
	_stats.text = "Zone %d  ·  players %d  ·  ping %s ms" % [_zone, _remotes.size() + 1, ping]


func _draw() -> void:
	draw_rect(Rect2(Vector2.ZERO, Vector2(_map_size)), Color("1d2a24"))
	var line: Color = Color(1, 1, 1, 0.05)
	for x: int in range(0, _map_size.x + 1, GRID):
		draw_line(Vector2(x, 0), Vector2(x, _map_size.y), line)
	for y: int in range(0, _map_size.y + 1, GRID):
		draw_line(Vector2(0, y), Vector2(_map_size.x, y), line)
	draw_rect(Rect2(Vector2.ZERO, Vector2(_map_size)), Color("f2b33d"), false, 3.0)


func _on_disconnected(_reason: String) -> void:
	get_tree().change_scene_to_file(LoginScene)
