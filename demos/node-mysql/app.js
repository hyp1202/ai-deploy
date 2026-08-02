const http = require("node:http");
http.createServer((request, response) => {
  if (request.url === "/health") { response.writeHead(200); response.end("ok"); return; }
  response.writeHead(404); response.end("not found");
}).listen(8080, "0.0.0.0");
