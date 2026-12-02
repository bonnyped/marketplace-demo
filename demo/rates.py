"""A deterministic, local stand-in for the currency rates API."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from urllib.parse import parse_qs, urlsplit


class RatesHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        request = urlsplit(self.path)
        if request.path != "/latest" or parse_qs(request.query).get("base") != ["EUR"]:
            self.send_error(404)
            return
        response = json.dumps({"success": True, "base": "EUR", "rates": {"USD": 1.2}})
        data = response.encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


if __name__ == "__main__":
    ThreadingHTTPServer(("0.0.0.0", 8080), RatesHandler).serve_forever()
