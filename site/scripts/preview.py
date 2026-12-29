"""Serve the production export on loopback for browser checks and local review."""

from functools import partial
from http.server import SimpleHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


class PreviewServer(ThreadingHTTPServer):
    # Older Python versions queue only five connections while Chrome fetches
    # styles and scripts in parallel, which can reset requests on macOS.
    request_queue_size = 128


class PreviewHandler(SimpleHTTPRequestHandler):
    protocol_version = "HTTP/1.1"


if __name__ == "__main__":
    output = Path(__file__).resolve().parents[1] / "out"
    if not (output / "index.html").is_file():
        raise SystemExit("Run npm run build in site/ first.")
    with PreviewServer(("127.0.0.1", 43822), partial(PreviewHandler, directory=str(output))) as server:
        print("Preview at http://127.0.0.1:43822/", flush=True)
        try:
            server.serve_forever()
        except KeyboardInterrupt:
            pass
