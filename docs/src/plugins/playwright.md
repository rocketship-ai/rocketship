# Playwright Plugin

Deterministic browser automation using Python scripts for precise DOM manipulation and fast assertions.

## Quick Start

```yaml
- name: "Navigate and verify"
  plugin: playwright
  config:
    role: script
    script: |
      from playwright.sync_api import expect

      page.goto("https://example.com")
      expect(page).to_have_url("https://example.com/")
      expect(page.locator("h1")).to_have_text("Example Domain")

      result = {"title": page.title()}
```

## Configuration

| Field | Description | Example |
|-------|-------------|---------|
| `role` | Must be `script` | `script` |
| `script` | Python Playwright code | See examples below |
| `env` | Environment variables for script | `{"KEY": "value"}` |
| `ws_endpoint` | Browser-level WebSocket for an externally managed browser. Omit `session_id` when this is set. | `{{ .env.BROWSER_WSS_ENDPOINT }}` |

**Note**: Browser session management and `session_id` are handled automatically - just specify `role: script` and your script.

## Use an externally managed browser

If a browser service gives you a browser-level `ws://` or `wss://` endpoint, pass it as `ws_endpoint`. Rocketship connects to that browser for the step and does not inject a local browser start or stop.

```yaml
- name: "Check a hosted browser"
  plugin: playwright
  config:
    role: script
    ws_endpoint: "{{ .env.BROWSER_WSS_ENDPOINT }}"
    script: |
      page.goto("https://example.com")
      result = {"title": page.title()}
```

Keep authenticated endpoint URLs in the environment or another secret store. They often contain a query-string token. The browser lifecycle remains managed by the service, so a later `stop` step cannot terminate it. For a hosted example, create a browser with [Cloudbrowser](https://cloudbrowser.tv/docs/connections) and pass its browser-level endpoint through `BROWSER_WSS_ENDPOINT`.

## Common Patterns

### Navigation & Interaction

```python
# Navigate
page.goto("https://example.com")
page.wait_for_load_state("networkidle")

# Click & fill
page.click("button#submit")
page.fill("input[name='email']", "test@example.com")
page.select_option("select#country", "US")

# Wait for elements
page.wait_for_selector("#content")
```

### Assertions

```python
from playwright.sync_api import expect

# Page assertions
expect(page).to_have_url("https://example.com/")
expect(page).to_have_title("Example Domain")

# Element assertions
expect(page.locator("h1")).to_have_text("Welcome")
expect(page.locator("#login")).to_be_visible()
expect(page.locator(".item")).to_have_count(5)
```

### Saving Data

```python
# Save to Rocketship state
result = {
  "title": page.title(),
  "url": page.url,
  "user_id": page.locator("#user-id").inner_text()
}
```

```yaml
save:
  - json_path: ".user_id"
    as: "user_id"
```

## Complete Example

```yaml
- name: "Login flow"
  plugin: playwright
  config:
    env:
      TEST_EMAIL: "{{ .env.TEST_EMAIL }}"
      TEST_PASSWORD: "{{ .env.TEST_PASSWORD }}"
    script: |
      import os
      from playwright.sync_api import expect

      page.goto("https://app.example.com/login")
      page.fill("input[name='email']", os.environ["TEST_EMAIL"])
      page.fill("input[name='password']", os.environ["TEST_PASSWORD"])
      page.click("button[type='submit']")

      expect(page).to_have_url("https://app.example.com/dashboard")
```

## Combining with Other Plugins

```yaml
# Get auth token from API
- name: "Get token"
  plugin: http
  config:
    method: POST
    url: "{{ .env.API_URL }}/auth/token"
  save:
    - json_path: ".token"
      as: "auth_token"

# Use in browser
- name: "Set token"
  plugin: playwright
  config:
    env:
      AUTH_TOKEN: "{{ auth_token }}"
    script: |
      import os
      page.goto("https://app.example.com")
      page.evaluate(f"localStorage.setItem('token', '{os.environ['AUTH_TOKEN']}')")
      page.reload()
```

## Best Practices

- **Use specific selectors**: Prefer IDs and data attributes over classes
- **Wait for elements**: Use `wait_for_selector` for dynamic content
- **Use expect**: Playwright's expect provides automatic retries
- **Pass secrets via env**: Never hardcode credentials in scripts

## Troubleshooting

| Issue | Solution |
|-------|----------|
| Browser won't start | Run `playwright install chromium` |
| Element not found | Add `wait_for_selector` before interacting |
| Timeout errors | Increase timeout in wait methods |
| Flaky tests | Use `expect` assertions with built-in retries |

## See Also

- [Agent Plugin](agent.md) - AI-powered browser testing
- [Browser Use Plugin](browser-use.md) - AI-driven browser automation
- [Variables](../features/variables.md) - Using environment variables
