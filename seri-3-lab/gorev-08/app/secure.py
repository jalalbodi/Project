import os
import subprocess


def ping_host(host: str) -> str:
    # Savunma: shell kapalı, argümanlar dizi olarak veriliyor.
    result = subprocess.check_output(["ping", "-c", "1", host], shell=False, text=True)
    return result


if __name__ == "__main__":
    host = os.environ.get("TARGET", "127.0.0.1")
    print(ping_host(host))
