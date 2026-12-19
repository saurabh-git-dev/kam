"""Serves the built demo (ATL-275) at /demo/ the way GitHub Pages would: gzip when the browser accepts it, and the
site's 404.html for an unknown path. Usage: python serve.py [port]"""
import gzip
import http.server
import os
import sys

out = os.path.join(os.path.dirname(os.path.abspath(__file__)), "out")
base = "/demo/"
packed = {}


class Handler(http.server.SimpleHTTPRequestHandler):
    extensions_map = {**http.server.SimpleHTTPRequestHandler.extensions_map, ".wasm": "application/wasm", ".mjs": "text/javascript"}

    def do_GET(self):
        path = self.path.split("?")[0]
        file = os.path.join(out, path[len(base):]) if path.startswith(base) else None
        if file and os.path.isdir(file):
            file = os.path.join(file, "index.html")
        status = 200
        if not file or not os.path.isfile(file):
            file, status = os.path.join(out, "404.html"), 404
        body = open(file, "rb").read()
        self.send_response(status)
        self.send_header("Content-Type", self.guess_type(file))
        self.send_header("Cache-Control", "max-age=600" if status == 200 else "no-store")
        if "gzip" in self.headers.get("Accept-Encoding", "") and not file.endswith(".gz"):
            if file not in packed:
                packed[file] = gzip.compress(body, 6)
            body = packed[file]
            self.send_header("Content-Encoding", "gzip")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)


port = int(sys.argv[1]) if len(sys.argv) > 1 else 8090
print(f"kam demo on http://127.0.0.1:{port}{base}")
http.server.ThreadingHTTPServer(("127.0.0.1", port), Handler).serve_forever()
