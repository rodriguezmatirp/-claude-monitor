import { useCallback } from "react";

/**
 * useApi — thin wrapper around fetch for the backend REST API.
 * All requests include the Bearer token from settings.
 */
export function useApi(baseUrl, apiKey) {
  const request = useCallback(async (method, path, body) => {
    const res = await fetch(`${baseUrl}${path}`, {
      method,
      headers: {
        "Content-Type":  "application/json",
        "Authorization": `Bearer ${apiKey}`,
      },
      ...(body ? { body: JSON.stringify(body) } : {}),
    });

    const ct = res.headers.get("content-type") || "";
    const data = ct.includes("application/json") ? await res.json() : await res.text();

    if (!res.ok) {
      const msg = (typeof data === "object" ? data?.message || data?.error : data) || `HTTP ${res.status}`;
      throw new Error(msg);
    }

    return data;
  }, [baseUrl, apiKey]);

  const get    = useCallback((path)        => request("GET",    path),       [request]);
  const post   = useCallback((path, body)  => request("POST",   path, body), [request]);
  const del    = useCallback((path)        => request("DELETE", path),       [request]);

  return { get, post, del };
}
