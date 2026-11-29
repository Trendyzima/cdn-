#!/usr/bin/env python3
"""Static safety checks for the production canonical-host routing workflow."""

from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[1]
WORKFLOW = (ROOT / ".github" / "workflows" / "restore-canonical-host-routing.yml").read_text(
    encoding="utf-8"
)
WRANGLER = (ROOT / "cloudflare" / "wrangler.toml").read_text(encoding="utf-8")
WORKER = (ROOT / "cloudflare" / "worker.js").read_text(encoding="utf-8")


class CanonicalHostRoutingGuardsTest(unittest.TestCase):
    def test_each_destructive_handoff_has_separate_default_off_approval(self):
        for name in (
            "confirm_canonical_host_routing:",
            "confirm_legacy_api_domain_transfer:",
            "confirm_legacy_webfinger_route_transfer:",
        ):
            self.assertIn(name, WORKFLOW)
        self.assertIn("CONFIRM_LEGACY_WEBFINGER_ROUTE_TRANSFER: ${{ inputs.confirm_legacy_webfinger_route_transfer }}", WORKFLOW)
        self.assertIn("default: false", WORKFLOW)

    def test_webfinger_preflight_requires_exact_legacy_owner_and_approval(self):
        self.assertIn('select(.pattern=="testagram.site/.well-known/webfinger*")', WORKFLOW)
        self.assertIn('[[ "$legacy_script" == "testagram-web" && -n "$legacy_route_id" ]]', WORKFLOW)
        self.assertIn('[[ "$CONFIRM_LEGACY_WEBFINGER_ROUTE_TRANSFER" == "true" ]]', WORKFLOW)
        self.assertIn("after staging acceptance", WORKFLOW)
        self.assertIn("refusing stale approval", WORKFLOW)

    def test_webfinger_delete_rechecks_exact_route_identity(self):
        self.assertIn('route_id="${{ steps.preflight.outputs.legacy_webfinger_route_id }}"', WORKFLOW)
        self.assertIn('.id == $id and .pattern == "testagram.site/.well-known/webfinger*" and .script == "testagram-web"', WORKFLOW)
        self.assertIn('DELETE "$API/zones/$zone_id/workers/routes/$route_id"', WORKFLOW)
        self.assertIn("Verified the stale WebFinger-to-Flutter route is removed", WORKFLOW)

    def test_failed_apex_verification_restores_only_the_exact_legacy_route(self):
        self.assertIn("Restore the exact legacy WebFinger route if apex verification fails", WORKFLOW)
        self.assertIn("steps.verify_gateway.outcome != 'success'", WORKFLOW)
        self.assertIn('.[0].script == "testagram-web"', WORKFLOW)
        self.assertIn('POST "$API/zones/$zone_id/workers/routes"', WORKFLOW)
        self.assertIn('{"pattern":"testagram.site/.well-known/webfinger*","script":"testagram-web"}', WORKFLOW)
        self.assertIn("Restored and verified the exact legacy WebFinger-to-testagram-web route", WORKFLOW)

    def test_apex_origin_preflight_requires_explicit_g3_disabled_responses(self):
        self.assertIn('federation_disabled_body="Federation is disabled until locked G3 protocol acceptance passes."', WORKFLOW)
        self.assertIn('assert_federation_disabled "NodeInfo discovery"', WORKFLOW)
        self.assertIn('assert_federation_disabled "WebFinger discovery"', WORKFLOW)
        self.assertIn('assert_federation_disabled "ActivityPub actor"', WORKFLOW)
        self.assertIn('[[ "$status" != "503" ]] || ! grep -Fqx "$federation_disabled_body" "$body"', WORKFLOW)

    def test_public_cutover_verification_keeps_federation_g3_gated(self):
        self.assertIn('Public NodeInfo, WebFinger and ActivityPub actor routes are confirmed fail-closed pending G3 protocol acceptance.', WORKFLOW)
        self.assertIn('Public apex NodeInfo did not preserve the expected G3 fail-closed response', WORKFLOW)
        self.assertIn('Public apex WebFinger did not preserve the expected G3 fail-closed response', WORKFLOW)
        self.assertIn('Public apex actor route did not preserve the expected G3 fail-closed response', WORKFLOW)
        self.assertNotIn('WebFinger reaches Federation.', WORKFLOW)

    def test_workflow_does_not_delete_other_routes_or_dns(self):
        self.assertNotIn('DELETE "$API/zones/$zone_id/workers/routes/"', WORKFLOW)
        self.assertNotIn('DELETE "$API/zones/$zone_id/dns_records/"', WORKFLOW)


    def test_api_and_apex_origins_share_the_protected_caddy_8443_listener(self):
        self.assertIn('API_ORIGIN="https://8443-${MACHINE_SUFFIX}.instabox.tech"', WORKFLOW)
        self.assertIn('APEX_ORIGIN="https://8443-${MACHINE_SUFFIX}.instabox.tech"', WORKFLOW)
        self.assertIn('CDN_ORIGIN="https://8081-${MACHINE_SUFFIX}.instabox.tech"', WORKFLOW)
        self.assertNotIn('API_ORIGIN="https://8080-', WORKFLOW)
        self.assertIn('expected_caddy_host = f"8443-{machine_suffix}.instabox.tech"', WORKFLOW)
        self.assertIn('expected_cdn_host = f"8081-{machine_suffix}.instabox.tech"', WORKFLOW)
        self.assertIn("API_ORIGIN and APEX_ORIGIN must use the same exact selected-machine 8443 Caddy origin", WORKFLOW)
        self.assertIn("CDN_ORIGIN must use the separate exact selected-machine 8081 Go CDN origin", WORKFLOW)

    def test_canonical_backend_api_edge_route_is_required_and_preserved(self):
        self.assertIn('select(.pattern=="api.testagram.site/*")', WORKFLOW)
        self.assertIn('[[ "$api_edge_script" == "testagram-api-edge" && -n "$api_edge_id" ]]', WORKFLOW)
        self.assertIn('[[ "$api_edge_route_count" == "1" ]]', WORKFLOW)
        self.assertIn('canonical_api_edge_route_id=$api_edge_id', WORKFLOW)
        self.assertIn("will preserve it throughout CDN custom-domain reconciliation", WORKFLOW)
        self.assertNotIn("CONFIRM_LEGACY_API_ROUTE_TRANSFER", WORKFLOW)
        self.assertNotIn("detach_legacy_api_route", WORKFLOW)

    def test_post_deploy_verifies_no_stale_cdn_cron_keepalive(self):
        self.assertIn("/workers/scripts/testagram-cdn/schedules", WORKFLOW)
        self.assertIn("((.result.schedules // []) | length == 0)", WORKFLOW)
        self.assertIn("no cron triggers or periodic machine keepalive", WORKFLOW)
        self.assertIn("[triggers]", WRANGLER)
        self.assertIn("crons = []", WRANGLER)
        self.assertNotIn("scheduled(", WORKER)

    def test_canonical_api_edge_route_is_reverified_after_cdn_deployment(self):
        self.assertIn('steps.preflight.outputs.canonical_api_edge_route_id', WORKFLOW)
        self.assertIn('.id == $id and .pattern == "api.testagram.site/*" and .script == "testagram-api-edge"', WORKFLOW)
        self.assertIn("Verified the canonical Backend API edge route remains in front of the CDN custom domain", WORKFLOW)

    def test_api_route_cutover_failure_rolls_forward_to_native_gateway(self):
        self.assertIn("steps.preflight.outputs.legacy_api_domain_id != ''", WORKFLOW)
        self.assertNotIn("steps.detach_legacy_api_route.outcome", WORKFLOW)
        self.assertIn("attach the native gateway after the failed cutover", WORKFLOW)


if __name__ == "__main__":
    unittest.main()
