---
name: fake-api-serves-every-update-route
description: "Use when a fake API in internal/provider/*_harness_test.go returns 405 'unsupported PATCH', or when writing a fake or test helper for a generated resource whose API has more than one update route."
---

# A fake API serves every update route of the API

**Trigger:** A unit test fails with `405 Method Not Allowed ... unsupported PATCH <path>` after the resource is regenerated against a newer API. Or a helper filters requests on `POST`/`PUT` and reads a body wrapper such as `body["connector"]`.

**Fix:**
- The fake serves each update route that the API has, not only the one that the pinned SDK calls. Example: `PUT /connectors` (wrapped body) and `PATCH /connectors/{id}?updateMask=...` (unwrapped body, unwrapped response). See `connectorFake.patch`.
- A PATCH fake applies only the fields of the mask, clears a masked field that the body leaves out, and rejects an empty mask or `*`.
- A test asserts what the fake API holds after the write, not the request shape. A PUT must resend a value; a PATCH need not, because the API keeps fields outside the mask.

**Why:** The generator picks the update route from the API. When the API publishes a PATCH, the regenerated resource switches to it, and a fake that knows only today's route fails tests that have no real fault.
