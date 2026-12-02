extends Node
## Autoload "Net": owns the WebSocket, encodes requests and turns server
## messages into typed signals. The only place that touches the wire format.

const Proto = preload("res://core/net/protocol.gd")

signal connected
signal disconnected(reason: String)
signal auth_succeeded(character_name: String)
signal world_entered(snapshot: Proto.WorldSnapshot)
signal entity_spawned(entity: Proto.EntitySpawned)
signal entity_despawned(id: int)
signal state_delta(delta: Proto.StateDelta)
signal server_error(code: int, detail: String)
signal pong_received(rtt_ms: int)

const INBOUND_BUFFER: int = 1 << 16

var _peer: WebSocketPeer = WebSocketPeer.new()
var _last_state: WebSocketPeer.State = WebSocketPeer.STATE_CLOSED
var _seq: int = 0
var _server_url: String = ""


func connect_to_server(url: String) -> Error:
	close()
	_peer = WebSocketPeer.new()
	_last_state = WebSocketPeer.STATE_CLOSED
	_peer.inbound_buffer_size = INBOUND_BUFFER
	_seq = 0
	_server_url = url
	var err: Error = _peer.connect_to_url(url)
	if err == OK:
		_last_state = WebSocketPeer.STATE_CONNECTING
	return err


func close() -> void:
	if _peer.get_ready_state() != WebSocketPeer.STATE_CLOSED:
		_peer.close()


func is_open() -> bool:
	return _peer.get_ready_state() == WebSocketPeer.STATE_OPEN


func is_open_for(url: String) -> bool:
	return is_open() and _server_url == url


func is_connecting() -> bool:
	return _peer.get_ready_state() == WebSocketPeer.STATE_CONNECTING


func _process(_delta: float) -> void:
	_peer.poll()
	var state: WebSocketPeer.State = _peer.get_ready_state()
	if state != _last_state:
		_on_state_changed(state)
	while _peer.get_available_packet_count() > 0:
		_handle(_peer.get_packet())


func _on_state_changed(state: WebSocketPeer.State) -> void:
	var previous: WebSocketPeer.State = _last_state
	_last_state = state
	if state == WebSocketPeer.STATE_OPEN:
		connected.emit()
	elif state == WebSocketPeer.STATE_CLOSED and previous != WebSocketPeer.STATE_CLOSED:
		var reason: String = _peer.get_close_reason()
		disconnected.emit(reason if reason != "" else "connection closed (%d)" % _peer.get_close_code())


# ---- requests ----

func send_register(username: String, password: String, character_name: String, race: int) -> void:
	var msg: Proto.ClientMessage = _new_message()
	var req: Proto.RegisterRequest = msg.new_register()
	req.set_username(username)
	req.set_password(password)
	req.set_character_name(character_name)
	req.set_race(race)
	_send(msg)


func send_login(username: String, password: String) -> void:
	var msg: Proto.ClientMessage = _new_message()
	var req: Proto.LoginRequest = msg.new_login()
	req.set_username(username)
	req.set_password(password)
	_send(msg)


func send_enter_world(map_id: int = 0) -> void:
	var msg: Proto.ClientMessage = _new_message()
	msg.new_enter_world().set_map_id(map_id)
	_send(msg)


func send_move(input_seq: int, dir: Vector2i) -> void:
	var msg: Proto.ClientMessage = _new_message()
	var move: Proto.MoveInput = msg.new_move()
	move.set_input_seq(input_seq)
	move.set_dir_x(dir.x)
	move.set_dir_y(dir.y)
	_send(msg)


func send_ping() -> void:
	var msg: Proto.ClientMessage = _new_message()
	msg.new_ping().set_client_time_ms(Time.get_ticks_msec())
	_send(msg)


func _new_message() -> Proto.ClientMessage:
	_seq += 1
	var msg: Proto.ClientMessage = Proto.ClientMessage.new()
	msg.set_seq(_seq)
	return msg


func _send(msg: Proto.ClientMessage) -> void:
	if not is_open():
		push_warning("send while not connected")
		return
	var err: Error = _peer.send(msg.to_bytes(), WebSocketPeer.WRITE_MODE_BINARY)
	if err != OK:
		push_warning("send failed: %s" % error_string(err))


# ---- responses ----

func _handle(bytes: PackedByteArray) -> void:
	var msg: Proto.ServerMessage = Proto.ServerMessage.new()
	if msg.from_bytes(bytes) != Proto.PB_ERR.NO_ERRORS:
		push_warning("dropping malformed server message")
		return
	match msg.get_payload_case():
		Proto.ServerMessage.PayloadCase.AUTH_RESULT:
			auth_succeeded.emit(msg.get_auth_result().get_character_name())
		Proto.ServerMessage.PayloadCase.WORLD_SNAPSHOT:
			world_entered.emit(msg.get_world_snapshot())
		Proto.ServerMessage.PayloadCase.ENTITY_SPAWNED:
			entity_spawned.emit(msg.get_entity_spawned())
		Proto.ServerMessage.PayloadCase.ENTITY_DESPAWNED:
			entity_despawned.emit(msg.get_entity_despawned().get_id())
		Proto.ServerMessage.PayloadCase.STATE_DELTA:
			state_delta.emit(msg.get_state_delta())
		Proto.ServerMessage.PayloadCase.PONG:
			pong_received.emit(Time.get_ticks_msec() - msg.get_pong().get_client_time_ms())
		Proto.ServerMessage.PayloadCase.ERROR:
			server_error.emit(msg.get_error().get_code(), msg.get_error().get_detail())
