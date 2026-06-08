import time
import board
import adafruit_dht
import requests

sensor = adafruit_dht.DHT22(board.D4, use_pulseio=False)

URL = "http://192.168.0.61:42069/save"
DEFAULT_DELAY = 2.0
MAX_BACKOFF = 30.0
BACKOFF_FACTOR = 1.3

current_delay = DEFAULT_DELAY

print("Iniciando leitura do sensor DHT22... Pressione Ctrl+C para sair.")

while True:
    try:
        time.sleep(current_delay)

        temperature = sensor.temperature
        humidity = sensor.humidity

        if temperature is None or humidity is None:
            print("Falha na leitura do sensor. Os dados retornaram vazios.")
            continue

        payload = {
            "humidity": humidity,
            "temperature": temperature,
            "sensor": "rpi",
        }
        response = requests.post(URL, json=payload, timeout=5)
        print(f"{payload}")
        print(f"{response.status_code}")

        current_delay = DEFAULT_DELAY

    except RuntimeError as err:
        print(f"RuntimeError: {err.args[0]}")
    except Exception as err:
        print(f"Erro crítico inesperado: {err}")
        current_delay = min(current_delay * BACKOFF_FACTOR, MAX_BACKOFF)
