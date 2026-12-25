## 2026-12-25 - A stub whose data never changes cannot test a cache
Learning: The stub identity provider always published the same signing keys, so removing the key refetch, its one-minute floor, or the key cache itself left the OIDC suite green.
Risk: Providers rotate keys without notice; a broken refetch refuses every sign-in until a restart, and a missing floor lets made-up key IDs flood the provider.
Action: For anything cached from outside, have the stub change its answer mid-test and count the reads (`TestARotatedSigningKeyIsPickedUpWithoutHammeringTheProvider`).
