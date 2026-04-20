import os
import subprocess


def ping_host(host: str) -> str:
    # KASITLI HATA: shell=True komut enjeksiyonuna açıktır.
    result = subprocess.check_output(f"ping -c 1 {host}", shell=True, text=True)
    return result


if __name__ == "__main__":
    host = os.environ.get("TARGET", "127.0.0.1")
    print(ping_host(host))
