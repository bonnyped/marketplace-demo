"""Run the same order workflow a reviewer can run after docker compose up."""
import json
import os
import subprocess
import time
from urllib.error import URLError
from urllib.request import Request, urlopen
from uuid import uuid4


def call(url, payload=None):
    data = None if payload is None else json.dumps(payload).encode("utf-8")
    request = Request(url, data=data, headers={"Content-Type": "application/json"})
    with urlopen(request, timeout=5) as response:
        return json.load(response)


def healthy(url):
    with urlopen(f"{url}/health", timeout=5) as response:
        return response.status == 200 and response.read().strip() == b"ok"


def wait_until(check, description, seconds=100):
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        try:
            result = check()
            if result:
                return result
        except (URLError, TimeoutError, subprocess.TimeoutExpired):
            pass
        time.sleep(2)
    raise RuntimeError(f"Timed out waiting for {description}")


def consumer_ready(group):
    result = subprocess.run(
        [
            "docker", "compose", "exec", "-T", "kafka",
            "/opt/kafka/bin/kafka-consumer-groups.sh", "--bootstrap-server",
            "kafka:9092", "--describe", "--group", group, "--state",
        ],
        capture_output=True, text=True, timeout=15, check=False,
    )
    return result.returncode == 0 and "Stable" in result.stdout.split()


def main():
    catalog_port = os.getenv("DEMO_CATALOG_PORT", "8080")
    orders_port = os.getenv("DEMO_ORDERS_PORT", "8082")
    catalog = f"http://127.0.0.1:{catalog_port}"
    orders = f"http://127.0.0.1:{orders_port}"
    wait_until(lambda: healthy(catalog), "catalog HTTP")
    wait_until(lambda: healthy(orders), "orders HTTP")
    for group in ("delivery-worker", "delivery-results"):
        wait_until(lambda: consumer_ready(group), group)

    suffix = uuid4().hex[:8]
    category = call(f"{catalog}/v1/category/create", {"name": f"Demo {suffix}"})
    product = call(
        f"{catalog}/v1/product/create",
        {"name": f"Notebook {suffix}", "price": 2500, "category_guid": category["guid"]},
    )
    order = call(
        f"{orders}/v1/order/create",
        {"currency": "USD", "items": [{"product_guid": product["guid"], "quantity": 2}]},
    )
    print(f"Order created: {order['guid']}")

    def calculated():
        result = call(f"{orders}/v1/order/{order['guid']}")
        return result if result["delivery_price"] else None

    result = wait_until(calculated, "delivery price")
    if result["currency"] != "USD" or result["delivery_price"] != 1200:
        raise RuntimeError(f"Unexpected delivery result: {result}")
    print(json.dumps({key: result[key] for key in ("guid", "currency", "delivery_price")}, indent=2))


if __name__ == "__main__":
    main()
