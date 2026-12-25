import unittest
from fastapi.testclient import TestClient
from main import app


class AppSpecTest(unittest.TestCase):
    def test_root_returns_greeting(self):
        response = TestClient(app).get("/")
        self.assertEqual(response.status_code, 200)
        self.assertEqual(response.json(), {"message": "Hello World"})
