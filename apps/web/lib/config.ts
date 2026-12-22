// The public name is configuration until trademark clearance (decision D1).
export function displayName(): string {
  return process.env.APP_DISPLAY_NAME || "Acordos (dev)";
}

export function apiBaseUrl(): string {
  return process.env.API_BASE_URL || "http://127.0.0.1:18080";
}

/** Where people open share links. Configuration until the domain is chosen (D1). */
export function webBaseUrl(): string {
  return process.env.WEB_BASE_URL || "http://127.0.0.1:3000";
}
