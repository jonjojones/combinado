import strings from "../../../packages/shared/strings/pt-BR.json";

export type StringKey = keyof typeof strings;

export function t(key: StringKey, values: Record<string, string> = {}): string {
  return strings[key].replace(/\{(\w+)\}/g, (match, name: string) => values[name] ?? match);
}
