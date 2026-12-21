#!/bin/bash
# Agent vouchers of this server's FLOP wallet, plus the farm's own history.
DIR=/opt/flop
[ -f "$DIR/wallet.json" ] || { echo "✗ FLOP agent is not installed (run: install flop)"; exit 0; }
ADDR=$(python3 -c 'import json;print(json.load(open("/opt/flop/wallet.json")).get("address",""))' 2>/dev/null)
echo "=== FLOP agent vouchers ==="
echo ""
echo "  wallet: $ADDR"
# Read from the public testnet RPC by a community lookup service (it sees only the address).
J=$(curl -fsS --max-time 15 "https://live.138-201-203-184.sslip.io/api/lookup?address=$ADDR" 2>/dev/null)
if [ -n "$J" ]; then
  printf '%s' "$J" | python3 -c '
import sys, json
d = json.load(sys.stdin)
v, f = d.get("vouchers", {}), d.get("flop", {})
def n(x):
    try: return float(x)
    except Exception: return None
free = n(f.get("free"))
if free is not None and free > 1e9: free /= 1e18
print("  agent vouchers:  %s" % v.get("agent", "?"))
print("  free FLOP:       %s" % (round(free, 4) if free is not None else f.get("free", "?")))
print("  transactions:    %s" % d.get("transactions_sent", "?"))
print("  read at:         %s" % d.get("read_at", d.get("time", "")))
' 2>/dev/null || echo "  (lookup answered something unexpected)"
else
  echo "  agent vouchers:  lookup unreachable, try again later"
fi
echo ""
LOG="$DIR/spender.log"
if [ -f "$LOG" ]; then
  python3 - "$LOG" <<'PY'
import re, sys, datetime, collections, warnings
warnings.filterwarnings("ignore")
ok = collections.Counter(); fail = collections.Counter(); vouch = []
for line in open(sys.argv[1], errors="ignore"):
    m = re.search(r'"ts":"([^"]+)","event":"([^"]+)"', line)
    if not m: continue
    day, ev = m.group(1)[:10], m.group(2)
    if ev == "session_ok": ok[day] += 1
    elif ev == "session_fail": fail[day] += 1
    elif ev == "balance":
        v = re.search(r'"vouchers:([0-9.]+)"', line)
        if v: vouch.append((m.group(1), float(v.group(1))))
print("  sessions in the last 7 days (settled / failed):")
today = datetime.datetime.utcnow().date()
for i in range(6, -1, -1):
    d = str(today - datetime.timedelta(days=i))
    bar = "#" * min(ok[d], 40)
    print("    %s  %3d / %-3d %s" % (d, ok[d], fail[d], bar))
if vouch:
    now = vouch[-1]
    cut = (datetime.datetime.utcnow() - datetime.timedelta(hours=24)).strftime("%Y-%m-%dT%H:%M:%SZ")
    before = [v for t, v in vouch if t <= cut]
    base = before[-1] if before else vouch[0][1]
    print("")
    print("  vouchers at last session: %s (%s)" % (now[1], now[0]))
    print("  gained in the last 24h:   %+.2f" % (now[1] - base))
print("  all time: %d settled, %d failed" % (sum(ok.values()), sum(fail.values())))
PY
else
  echo "  no sessions yet: the spender starts after the first faucet grant"
fi
echo ""
echo "  Unofficial numbers. Flop Labs counts vouchers on-chain; the airdrop uses their records."
echo ""
