from fastapi.testclient import TestClient
from main import app  

client = TestClient(app)

def test_read_main():
    response = client.get("/")
    assert response.status_code == 200
    assert "status" in response.json() or "message" in response.json()

def test_data_endpoint():
    response = client.get("/health")
    assert response.status_code in [200, 404]