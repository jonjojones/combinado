import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import claims from "../../../packages/shared/fixtures/prohibited-claims.json";
import strings from "../../../packages/shared/strings/pt-BR.json";
import { t } from "../lib/strings";

const offline = readFileSync(new URL("../public/offline.html", import.meta.url), "utf8");

describe("pt-BR copy", () => {
  it("makes no prohibited claim", () => {
    const copy = `${Object.values(strings).join("\n")}\n${offline}`.toLocaleLowerCase("pt-BR");
    for (const claim of claims) expect(copy).not.toContain(claim);
  });

  it("keeps the static offline page in step with the shared strings", () => {
    expect(offline).toContain(strings["offline.title"]);
    expect(offline).toContain(strings["offline.body"]);
  });

  it("fills placeholders", () => {
    expect(t("health.version", { version: "1.2.3" })).toBe("Versão 1.2.3");
  });
});
