import httpx
import requests

# ruleid: internal.insecure-tls
requests.get(url, verify=False)
# ruleid: internal.insecure-tls
client = httpx.Client(verify = False)

# ok: internal.insecure-tls
requests.get(url, verify="/etc/ssl/certs/ca.pem")
# ok: internal.insecure-tls
client = httpx.Client(verify=True)
