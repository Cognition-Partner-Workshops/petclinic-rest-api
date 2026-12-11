#!/usr/bin/env python3
"""Send N GET requests with C concurrent workers; used to warm services before measuring memory."""
import sys
import time
import urllib.request
from concurrent.futures import ThreadPoolExecutor

base, total, workers = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
paths = ["/api/owners", "/api/owners/3", "/api/pets", "/api/vets", "/api/visits", "/api/pettypes", "/api/specialties"]


def hit(i):
    with urllib.request.urlopen(base + paths[i % len(paths)], timeout=10) as r:
        r.read()
        return r.status


start = time.monotonic()
with ThreadPoolExecutor(workers) as pool:
    statuses = list(pool.map(hit, range(total)))
bad = sum(1 for s in statuses if s != 200)
print(f"{total} requests, {bad} non-200, {time.monotonic() - start:.1f}s")
sys.exit(1 if bad else 0)
