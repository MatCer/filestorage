/** Datalist options that complete the last name of a comma-separated recipient list. */
export function completeRecipients(value: string, usernames: string[]): string[] {
  const names = value.split(",").map((name) => name.trim());
  const typed = names.pop()?.toLowerCase() ?? "";
  return usernames
    .filter((name) => !names.includes(name) && name.toLowerCase().includes(typed))
    .map((name) => [...names, name].join(", "));
}
