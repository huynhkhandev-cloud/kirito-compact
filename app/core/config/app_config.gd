class_name AppConfig
extends RefCounted
## Resolves the game server URL for the current platform and build.

const DEFAULT_PORT: int = 7777
const CONFIG_PATH: String = "user://config.cfg"


static func server_url() -> String:
	if OS.has_feature("web"):
		var host: String = str(JavaScriptBridge.eval("window.location.hostname", true))
		var secure: bool = str(JavaScriptBridge.eval("window.location.protocol", true)) == "https:"
		return "%s://%s:%d/ws" % ["wss" if secure else "ws", host, DEFAULT_PORT]
	var cfg: ConfigFile = ConfigFile.new()
	if cfg.load(CONFIG_PATH) == OK:
		return str(cfg.get_value("net", "server_url", default_url()))
	return default_url()


static func default_url() -> String:
	return "ws://127.0.0.1:%d/ws" % DEFAULT_PORT


static func save_server_url(url: String) -> void:
	if OS.has_feature("web"):
		return
	var cfg: ConfigFile = ConfigFile.new()
	cfg.load(CONFIG_PATH)
	cfg.set_value("net", "server_url", url)
	var err: Error = cfg.save(CONFIG_PATH)
	if err != OK:
		push_warning("could not save config: %s" % error_string(err))
