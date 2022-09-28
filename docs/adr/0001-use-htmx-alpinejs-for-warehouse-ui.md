# 1. Use HTMX and Alpine.js for UI Rendering

* Date: 2022-01-15
* Status: Accepted

## Context and Problem Statement

Warehouse operators require fast, responsive interactions for inventory lookup, receiving logging, and picking confirmation. Building a single-page application (SPA) with modern JS frameworks (React/Vue) adds extra build complexity, asset footprint, and client-side complexity that is unneeded for internal business utilities.

## Decision Drivers

- Fast server-driven execution using Go standard html/template.
- Minimal Javascript infrastructure required on corporate warehouse terminals.
- Seamless server-side rendered dynamic UI without full web page reloads.

## Considered Options

1. React / Vue 3 SPA with REST API
2. Traditional server-rendered HTML forms with full page refreshes
3. HTMX + Alpine.js 3 for lightweight dynamic HTML updates

## Decision Outcome

Chosen Option: **HTMX + Alpine.js 3**.

HTMX handles live dynamic HTML partial replacements (live stock lookup, modal loading, dynamic table rows), while Alpine.js manages local client state (modal dialog visibility, dropdowns, client-side input validation).

### Consequences

- Positive: Zero JS bundle build steps required for core interactivity.
- Positive: Faster development velocity since domain logic stays inside Go handlers.
- Negative: Dynamic endpoints must return HTML partials instead of raw JSON data.
