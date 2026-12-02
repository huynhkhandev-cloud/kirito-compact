extends SceneTree
## Smoke test against a running server, using the real client networking code:
## two clients register, enter the world, A moves and B must see it.
## Run: make smoke-client   (server URL from SMOKE_SERVER_URL, default ws://gameserver:7777/ws)

const NetClient: GDScript = preload("res://core/net/net_client.gd")
const Proto = preload("res://core/net/protocol.gd")
const TIMEOUT_MS: int = 10000

var _a: Node
var _b: Node
var _snap_a: Proto.WorldSnapshot
var _snap_b: Proto.WorldSnapshot
var _saw_move: bool = false
var _started: int = 0


func _initialize() -> void:
	var url: String = OS.get_environment("SMOKE_SERVER_URL")
	if url == "":
		url = "ws://gameserver:7777/ws"
	_started = Time.get_ticks_msec()
	_a = _client(url, "a")
	_b = _client(url, "b")


func _client(url: String, tag: String) -> Node:
	var c: Node = NetClient.new()
	root.add_child(c)
	var user: String = "smoke%s%d" % [tag, randi() % 1000000]
	c.connected.connect(func() -> void: c.call("send_register", user, "smoke-password", user.substr(0, 12), Proto.Race.SAGE))
	c.auth_succeeded.connect(func(_n: String) -> void: c.call("send_enter_world"))
	c.server_error.connect(func(code: int, detail: String) -> void: _fail("%s server error %d: %s" % [tag, code, detail]))
	c.world_entered.connect(func(s: Proto.WorldSnapshot) -> void: _on_entered(tag, s))
	if tag == "b":
		c.state_delta.connect(_on_b_delta)
	c.call("connect_to_server", url)
	return c


func _on_entered(tag: String, snap: Proto.WorldSnapshot) -> void:
	if tag == "a":
		_snap_a = snap
	else:
		_snap_b = snap
	if _snap_a != null and _snap_b != null:
		_a.call("send_move", 1, Vector2i(127, 0))


func _on_b_delta(delta: Proto.StateDelta) -> void:
	for s: Proto.EntityState in delta.get_entities():
		if _snap_a != null and s.get_id() == _snap_a.get_self_id():
			_saw_move = true


func _process(_delta: float) -> bool:
	if _saw_move:
		print("SMOKE OK: client B saw client A move (zone %d)" % _snap_a.get_zone())
		quit(0)
	elif Time.get_ticks_msec() - _started > TIMEOUT_MS:
		_fail("timeout (a entered: %s, b entered: %s)" % [_snap_a != null, _snap_b != null])
	return false


func _fail(message: String) -> void:
	printerr("SMOKE FAIL: " + message)
	quit(1)
