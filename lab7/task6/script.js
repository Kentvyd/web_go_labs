var name = prompt("Ваше имя:") || "Аноним";
var ws = new WebSocket("ws://" + location.host + "/ws?name=" + encodeURIComponent(name));
var chat = document.getElementById("chat");

ws.onmessage = function (e) {
	var line = document.createElement("div");
	line.textContent = e.data;
	chat.appendChild(line);
	chat.scrollTop = chat.scrollHeight;
};

function sendMsg() {
	var input = document.getElementById("msg");
	if (input.value) {
		ws.send(input.value);
		input.value = "";
	}
}

document.getElementById("msg").addEventListener("keydown", function (e) {
	if (e.key === "Enter") {
		sendMsg();
	}
});
