"use client";

import { useFormStatus } from "react-dom";

export function SubmitButton({ label, busyLabel }: { label: string; busyLabel: string }) {
  const { pending } = useFormStatus();
  return (
    <button className="primary" type="submit" disabled={pending}>
      {pending ? busyLabel : label}
    </button>
  );
}
