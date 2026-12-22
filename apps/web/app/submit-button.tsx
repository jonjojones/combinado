"use client";

import { useFormStatus } from "react-dom";

export function SubmitButton({
  label,
  busyLabel,
  name,
  value,
  secondary = false,
}: {
  label: string;
  busyLabel: string;
  name?: string;
  value?: string;
  secondary?: boolean;
}) {
  const { pending } = useFormStatus();
  return (
    <button className={secondary ? "secondary" : "primary"} type="submit" disabled={pending} name={name} value={value}>
      {pending ? busyLabel : label}
    </button>
  );
}
