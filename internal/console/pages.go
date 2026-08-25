package console

import "net/http"

func (s *Server) render(w http.ResponseWriter, title, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(pageShell(title, body)))
}

func pageShell(title, body string) string {
	return `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<title>` + title + `</title>
<style>
body{font-family:system-ui,sans-serif;margin:24px;color:#222}
nav a{margin-right:14px;text-decoration:none;color:#1a5fb4}
table{border-collapse:collapse;margin-top:12px}
td,th{border:1px solid #ccc;padding:6px 10px;text-align:left}
.badge{display:inline-block;padding:2px 8px;border-radius:10px;color:#fff}
.ok{background:#2e9e5b}.warn{background:#d97706}.bad{background:#c0392b}
</style>
</head>
<body>
<h1>智慧电梯群控系统</h1>
<nav>
<a href="/elevators">elevators</a>
<a href="/calls">calls</a>
<a href="/dispatch">dispatch</a>
<a href="/alarms">alarms</a>
</nav>
<hr>
` + body + `
</body>
</html>`
}
