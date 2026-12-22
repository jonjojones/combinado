"use client";

import { useState, useSyncExternalStore } from "react";

/** Without JavaScript the link is still there to select and copy. */
export function Share({ url, shareLabel, copyLabel, copiedLabel }: { url: string; shareLabel: string; copyLabel: string; copiedLabel: string }) {
  const [copied, setCopied] = useState(false);
  // False on the server and during hydration, so both render the same thing first.
  const canShare = useSyncExternalStore(
    () => () => {},
    () => typeof navigator.share === "function",
    () => false,
  );
  return (
    <div className="share">
      <input readOnly value={url} aria-label={copyLabel} onFocus={(e) => e.currentTarget.select()} />
      <div className="actions">
        {canShare && (
          <button className="primary" type="button" onClick={() => navigator.share({ url }).catch(() => undefined)}>
            {shareLabel}
          </button>
        )}
        <button
          className={canShare ? "secondary" : "primary"}
          type="button"
          onClick={() =>
            navigator.clipboard
              .writeText(url)
              .then(() => setCopied(true))
              .catch(() => undefined)
          }
        >
          {copied ? copiedLabel : copyLabel}
        </button>
      </div>
      <p role="status" className="visually-hidden">
        {copied ? copiedLabel : ""}
      </p>
    </div>
  );
}
