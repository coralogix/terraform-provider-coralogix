---
name: fake-api-follows-the-contract
description: "Use when a harness fake in internal/provider/*_test.go fails only after a regeneration against a newer API: 405 'unsupported PATCH', 'want one write, got 2', or a dry run stored as a write."
---

# A fake API follows the contract, not the pinned SDK

**Trigger:** A unit test of a generated resource fails after a regeneration against a newer API or an SDK bump, with no real fault. Examples: `405 ... unsupported PATCH <path>`; `want one write, got 2`; the fake holds a value from a request that only checked.

**Fix:**
- New update route: the fake serves each update route that the API has, not only the one that the pinned SDK calls. Example: `PUT /connectors` (wrapped body) and `PATCH /connectors/{id}?updateMask=...`. See `connectorFake.patch`. A PATCH fake applies only the fields of the mask, clears a masked field that the body leaves out, and rejects an empty mask or `*`.
- New `validate_only` (AIP-163): the generated plan sends the write as a dry run. `redirectTransport` in `protocol_harness_test.go` answers every dry run (query `validate_only=true`, or body `"validateOnly": true`) with an empty 200, so no fake sees it. Install a fake through `redirectTransport`; do not point a client at the fake's URL directly.
- A test asserts what the fake holds after the write, not the request method, wrapper, or count of all requests.

**Why:** The generator derives requests from the API. When the API adds a route or a request flag, the regenerated resource sends new requests, and a fake that knows only today's API fails every test of that resource.
