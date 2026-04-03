import requests
from requests.exceptions import ProxyError, ConnectionError
import sys

# Proxy configuration
PROXY_HOST = 'localhost'
PROXY_PORT = '8080'
PROXY_USER = 'pro'
PROXY_PASS = 'password'

# URLs to test
URL_HTTP = 'http://example.com'
URL_HTTPS = 'https://example.com'

# Proxies without auth
proxies_no_auth = {
    'http': f'http://{PROXY_HOST}:{PROXY_PORT}',
    'https': f'http://{PROXY_HOST}:{PROXY_PORT}'
}

# Proxies with auth
proxies_auth = {
    'http': f'http://{PROXY_USER}:{PROXY_PASS}@{PROXY_HOST}:{PROXY_PORT}',
    'https': f'http://{PROXY_USER}:{PROXY_PASS}@{PROXY_HOST}:{PROXY_PORT}'
}

def test_proxy(name, url, proxies, expected_status=200):
    print(f"--- Testing {name} ---")
    print(f"URL: {url}")
    print(f"Proxies Configured: {'Yes (with auth)' if '@' in proxies['http'] else 'Yes (no auth)'}")
    
    try:
        # Ignore warnings for unverified HTTPS requests when verify=False
        import urllib3
        urllib3.disable_warnings(urllib3.exceptions.InsecureRequestWarning)
        
        response = requests.get(url, proxies=proxies, timeout=5, verify=False)
        print(f"Status Code: {response.status_code}")
        if response.status_code == expected_status:
            print("[SUCCESS] TEST PASSED")
        else:
            print(f"[FAILED] TEST FAILED: Expected {expected_status}, got {response.status_code}")
    except ProxyError as e:
        # requests may raise ProxyError on 407
        if expected_status == 407:
            print(f"Received expected ProxyError: {e}")
            print("[SUCCESS] TEST PASSED")
        else:
            print(f"[FAILED] TEST FAILED: Unexpected ProxyError: {e}")
    except Exception as e:
        print(f"[FAILED] TEST FAILED: Exception: {e}")
    print()

if __name__ == '__main__':
    print("Starting Proxy Tests...\n")
    
    # 1. Test HTTP without Auth (Should fail with 407)
    test_proxy("HTTP Without Auth", URL_HTTP, proxies_no_auth, expected_status=407)
    
    # 2. Test HTTPS without Auth (Should fail with 407)
    test_proxy("HTTPS Without Auth", URL_HTTPS, proxies_no_auth, expected_status=407)
    
    # 3. Test HTTP with Auth (Should succeed with 200)
    test_proxy("HTTP With Auth", URL_HTTP, proxies_auth, expected_status=200)
    
    # 4. Test HTTPS with Auth (Should succeed with 200)
    test_proxy("HTTPS With Auth", URL_HTTPS, proxies_auth, expected_status=200)
