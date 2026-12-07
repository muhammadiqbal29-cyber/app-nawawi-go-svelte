import base64
import json
import pathlib
import sys
import tempfile
import unittest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import cloudflare_dns as cdns


class FakeResponse:
    def __init__(self, payload: dict):
        self._bytes = json.dumps(payload).encode("utf-8")

    def read(self):
        return self._bytes

    def __enter__(self):
        return self

    def __exit__(self, *args):
        return False


class TestCloudflareDns(unittest.TestCase):
    def test_parse_cert_pem(self):
        raw_json = json.dumps({"zoneID": "z123", "accountID": "a456", "apiToken": "tok789"}).encode()
        b64 = base64.b64encode(raw_json).decode()
        content = f"-----BEGIN ARGO TUNNEL TOKEN-----\n{b64}\n-----END ARGO TUNNEL TOKEN-----\n"
        with tempfile.TemporaryDirectory() as td:
            p = pathlib.Path(td) / "cert.pem"
            p.write_text(content, encoding="utf-8")
            parsed = cdns.parse_cert_pem(p)
        self.assertEqual(parsed, {"zone_id": "z123", "account_id": "a456", "api_token": "tok789"})

    def test_restore_hostname_replaces_cname_with_vps_a_record(self):
        calls = []

        def fake_open(req, timeout=15):
            calls.append((req.get_method(), req.full_url, req.data))
            if req.get_method() == "GET":
                return FakeResponse(
                    {
                        "success": True,
                        "result": [
                            {
                                "id": "rec-cname-1",
                                "type": "CNAME",
                                "content": "d74285f5-22bf-4483-a03e-4cc012138870.cfargotunnel.com",
                                "proxied": True,
                            }
                        ],
                    }
                )
            return FakeResponse({"success": True, "result": {}})

        msg = cdns.restore_hostname_to_vps(
            "z123",
            "web.islamimamnawawi.sch.id",
            "tok",
            vps_ip="210.79.190.11",
            only_if_tunnel_uuid="d74285f5-22bf-4483-a03e-4cc012138870",
            opener=fake_open,
        )
        self.assertIn("dikembalikan ke A -> 210.79.190.11", msg)
        self.assertEqual([c[0] for c in calls], ["GET", "DELETE", "POST"])
        self.assertTrue(calls[1][1].endswith("/dns_records/rec-cname-1"))
        posted = json.loads(calls[2][2].decode())
        self.assertEqual(
            posted,
            {
                "type": "A",
                "name": "web.islamimamnawawi.sch.id",
                "content": "210.79.190.11",
                "ttl": 1,
                "proxied": True,
            },
        )

    def test_restore_skips_when_if_tunnel_uuid_does_not_match(self):
        calls = []

        def fake_open(req, timeout=15):
            calls.append((req.get_method(), req.full_url))
            return FakeResponse(
                {
                    "success": True,
                    "result": [{"id": "rec-a-1", "type": "A", "content": "210.79.190.11", "proxied": True}],
                }
            )

        msg = cdns.restore_hostname_to_vps(
            "z123",
            "web.islamimamnawawi.sch.id",
            "tok",
            only_if_tunnel_uuid="d74285f5-22bf-4483-a03e-4cc012138870",
            opener=fake_open,
        )
        self.assertTrue(msg.startswith("SKIP:"))
        self.assertEqual(len(calls), 1)


if __name__ == "__main__":
    unittest.main()
