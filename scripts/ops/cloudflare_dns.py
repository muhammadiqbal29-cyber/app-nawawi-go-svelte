#!/usr/bin/env python3
"""Kelola DNS Cloudflare (web & api) langsung dari laptop memakai ~/.cloudflared/cert.pem."""

import argparse
import base64
import json
import pathlib
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

DEFAULT_CERT_PATH = pathlib.Path.home() / ".cloudflared" / "cert.pem"
DEFAULT_HOSTS = ["web.islamimamnawawi.sch.id", "api.islamimamnawawi.sch.id"]
DEFAULT_VPS_IP = "210.79.190.11"


def parse_cert_pem(cert_path: pathlib.Path = DEFAULT_CERT_PATH) -> dict:
    txt = pathlib.Path(cert_path).read_text(encoding="utf-8")
    m = re.search(
        r"BEGIN ARGO TUNNEL TOKEN-----\s*(.*?)\s*-----END ARGO TUNNEL TOKEN",
        txt,
        re.S,
    )
    if not m:
        raise ValueError(f"Format token Cloudflare tidak ditemukan di {cert_path}")
    raw = base64.b64decode("".join(m.group(1).split()))
    obj = json.loads(raw.decode("utf-8"))
    if not obj.get("zoneID") or not obj.get("apiToken"):
        raise ValueError(f"zoneID atau apiToken kosong di {cert_path}")
    return {
        "zone_id": obj["zoneID"],
        "account_id": obj.get("accountID", ""),
        "api_token": obj["apiToken"],
    }


def cf_request(
    method: str,
    path: str,
    api_token: str,
    payload: dict | None = None,
    opener=urllib.request.urlopen,
) -> dict:
    url = f"https://api.cloudflare.com/client/v4{path}"
    data = json.dumps(payload).encode("utf-8") if payload is not None else None
    req = urllib.request.Request(
        url,
        data=data,
        method=method,
        headers={
            "Authorization": f"Bearer {api_token}",
            "Content-Type": "application/json",
        },
    )
    try:
        with opener(req, timeout=15) as resp:
            body = json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as exc:
        err_body = exc.read().decode("utf-8", errors="replace")
        raise RuntimeError(f"Cloudflare API HTTP {exc.code} pada {method} {path}: {err_body}") from exc

    if not body.get("success"):
        raise RuntimeError(f"Cloudflare API gagal pada {method} {path}: {body.get('errors')}")
    return body


def list_records(zone_id: str, hostname: str, api_token: str, opener=urllib.request.urlopen) -> list[dict]:
    q = urllib.parse.urlencode({"name": hostname})
    body = cf_request("GET", f"/zones/{zone_id}/dns_records?{q}", api_token, opener=opener)
    return body.get("result", [])


def restore_hostname_to_vps(
    zone_id: str,
    hostname: str,
    api_token: str,
    vps_ip: str = DEFAULT_VPS_IP,
    only_if_tunnel_uuid: str | None = None,
    opener=urllib.request.urlopen,
) -> str:
    records = list_records(zone_id, hostname, api_token, opener=opener)
    cnames = [r for r in records if r.get("type") == "CNAME"]
    a_recs = [r for r in records if r.get("type") == "A"]

    if only_if_tunnel_uuid:
        expected_target = f"{only_if_tunnel_uuid}.cfargotunnel.com"
        if not any((r.get("content") or "").lower() == expected_target.lower() for r in cnames):
            return f"SKIP: {hostname} tidak sedang mengarah ke tunnel {only_if_tunnel_uuid}"

    for cname in cnames:
        cf_request("DELETE", f"/zones/{zone_id}/dns_records/{cname['id']}", api_token, opener=opener)

    if len(a_recs) == 1:
        rec = a_recs[0]
        if rec.get("content") == vps_ip and rec.get("proxied") is True and not cnames:
            return f"OK: {hostname} sudah menunjuk ke VPS ({vps_ip})"
        cf_request(
            "PUT",
            f"/zones/{zone_id}/dns_records/{rec['id']}",
            api_token,
            payload={"type": "A", "name": hostname, "content": vps_ip, "ttl": 1, "proxied": True},
            opener=opener,
        )
        return f"OK: {hostname} diperbarui ke A -> {vps_ip} (Proxied)"

    for extra_a in a_recs:
        cf_request("DELETE", f"/zones/{zone_id}/dns_records/{extra_a['id']}", api_token, opener=opener)

    cf_request(
        "POST",
        f"/zones/{zone_id}/dns_records",
        api_token,
        payload={"type": "A", "name": hostname, "content": vps_ip, "ttl": 1, "proxied": True},
        opener=opener,
    )
    return f"OK: {hostname} dikembalikan ke A -> {vps_ip} (Proxied)"


def cmd_status(args) -> int:
    auth = parse_cert_pem(pathlib.Path(args.cert))
    for host in args.hosts:
        records = list_records(auth["zone_id"], host, auth["api_token"])
        if not records:
            print(f"{host}: (tidak ada record DNS)")
            continue
        summary = ", ".join(
            f"{r.get('type')} -> {r.get('content')} (proxied={r.get('proxied')})" for r in records
        )
        print(f"{host}: {summary}")
    return 0


def cmd_restore(args) -> int:
    auth = parse_cert_pem(pathlib.Path(args.cert))
    for host in args.hosts:
        msg = restore_hostname_to_vps(
            auth["zone_id"],
            host,
            auth["api_token"],
            vps_ip=args.vps_ip,
            only_if_tunnel_uuid=args.if_tunnel_uuid,
        )
        print(msg)
    return 0


def main(argv=None) -> int:
    parser = argparse.ArgumentParser(description="Kelola DNS Cloudflare SIAKAD via ~/.cloudflared/cert.pem")
    parser.add_argument("--cert", default=str(DEFAULT_CERT_PATH), help="Path cert.pem cloudflared")
    parser.add_argument("--hosts", nargs="+", default=DEFAULT_HOSTS, help="Daftar hostname")

    sub = parser.add_subparsers(dest="command", required=True)
    sub.add_parser("status", help="Lihat record DNS aktif saat ini")

    p_res = sub.add_parser("restore-vps", help="Kembalikan DNS ke A record VPS utama")
    p_res.add_argument("--vps-ip", default=DEFAULT_VPS_IP, help="IP VPS tujuan")
    p_res.add_argument(
        "--if-tunnel-uuid",
        default=None,
        help="Hanya kembalikan jika hostname masih mengarah ke tunnel UUID ini",
    )

    args = parser.parse_args(argv)
    if args.command == "status":
        return cmd_status(args)
    if args.command == "restore-vps":
        return cmd_restore(args)
    return 2


if __name__ == "__main__":
    sys.exit(main())
