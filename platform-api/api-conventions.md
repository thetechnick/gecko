# API Conventions

Note: Key words follow RFC 2119 / BCP 14 of the IETF.

## General
- All Public API fields MUST have validation configured.
- Field validation SHOULD be as narrow as possible, opening up validation later is easy. Making it more narrow later may lead to clients breaking.
- When mapped to HyperShift APIs fields MUST have the same or more narrow validation configured.
- Controllers MUST be able to reconstruct all data under Status.
- Decision by controllers MUST be placed in Spec.
- Controller decisions MUST never be placed in the public API object Spec to prevent users from overriding them.
- Object MUST embed all data required for operation and cannot rely in pulling information from a reference.
- Objects MAY still reference other resources they belong to.
- Fields MUST have a documentation block to explain the usage and purpose of the field.
- All API fields MUST pass `golangci-lint` using the `sigs.k8s.io/kube-api-linter` plugin.
- Field validation code SHOULD prefer go code over CEL, because it can be tested with unittests.
- Field validation taken from the HyperShift project SHOULD still use CEL for simplicity.
- Field validation MUST be lightweight and should not add delays to the admission chain.
- Field validation MUST NOT rely on external systems to produce results.

## Public API
- API fields MUST only be put into the public API when they don't contain internal information.
- All Public API fields MUST have maximum length specified to prevent public API users from storing unlimited amounts of data. This includes all strings, arrays/lists and strings as list/array members.
- Internal Controller decisions MAY be reported under Status if no internal information is exposed.

## Internal Information
Internal information that is not intended for publication and MUST stay within the private API.
- Information that can identify management clusters or other parts of internal RH infrastructure.
- Internal network information that cannot be reached by end-users.
- References to internal RH systems or abbreviations.
- Any form of credentials.