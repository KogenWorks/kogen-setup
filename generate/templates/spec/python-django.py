import io
import unittest
from config.wsgi import application


class AppSpecTest(unittest.TestCase):
    def test_root_responds_ok(self):
        status_holder = []

        def start_response(status, headers, exc_info=None):
            status_holder.append(status)

        environ = {
            "REQUEST_METHOD": "GET",
            "PATH_INFO": "/",
            "QUERY_STRING": "",
            "SERVER_NAME": "127.0.0.1",
            "SERVER_PORT": "8000",
            "SERVER_PROTOCOL": "HTTP/1.1",
            "wsgi.version": (1, 0),
            "wsgi.url_scheme": "http",
            "wsgi.input": io.BytesIO(),
            "wsgi.errors": io.StringIO(),
            "wsgi.multithread": False,
            "wsgi.multiprocess": False,
            "wsgi.run_once": False,
        }
        body = b"".join(application(environ, start_response))
        self.assertTrue(status_holder and status_holder[0].startswith("200 "))
        self.assertTrue(len(body) > 0)
