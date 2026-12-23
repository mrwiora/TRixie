import { PrinterNotReadyError } from "ptouch-web";
import { Api, ApiError } from "./api.ts";
import type { Item, Owner, Prefix, Session } from "./api.ts";
import { hasText, t } from "./i18n.svelte.ts";
import type { Access } from "./pairing.ts";

export interface Connection extends Access {
  name: string;
}

const STORAGE_KEY = "trixie.connections";

function stored(): Connection[] {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? "[]");
    return Array.isArray(value) ? value : [];
  } catch {
    return [];
  }
}

/** Everything the views share. The first connection is the active one. */
class AppState {
  connections = $state<Connection[]>(stored());
  session = $state<Session | null>(null);
  items = $state<Item[]>([]);
  owners = $state<Owner[]>([]);
  prefixes = $state<Prefix[]>([]);
  loadError = $state("");
  /** The connect screen is open although a connection exists. */
  connecting = $state(false);
  toast = $state<{ text: string; bad: boolean } | null>(null);

  readonly active = $derived<Connection | undefined>(this.connections[0]);
  readonly api = $derived(this.active ? new Api(this.active) : null);
  #toastTimer: ReturnType<typeof setTimeout> | undefined;

  async load(): Promise<void> {
    const api = this.api;
    if (!api) return;
    this.loadError = "";
    try {
      const [session, items, owners, prefixes] = await Promise.all([
        api.session(), api.items(), api.owners(), api.prefixes(),
      ]);
      if (api !== this.api) return; // switched meanwhile
      const collator = new Intl.Collator(undefined, { numeric: true });
      this.items = items.sort((a, b) => collator.compare(a.code, b.code));
      this.owners = owners.sort((a, b) => collator.compare(a.name, b.name));
      this.prefixes = prefixes;
      this.session = session;
      if (this.connections[0].name !== session.workspace.name) {
        this.#store(this.connections.map((c, i) => (i === 0 ? { ...c, name: session.workspace.name } : c)));
      }
    } catch (error) {
      if (api === this.api) this.loadError = describe(error);
    }
  }

  /** Add a connection, or move an existing one to the front. */
  connect(connection: Connection): void {
    this.#leave();
    this.#store([connection, ...this.connections.filter((c) => c.secret !== connection.secret)]);
  }

  disconnect(connection: Connection): void {
    if (connection.secret === this.active?.secret) this.#leave();
    this.#store(this.connections.filter((c) => c.secret !== connection.secret));
  }

  ownerNames(item: Item): string {
    return item.ownerIds.map((id) => this.owners.find((o) => o.id === id)?.name).filter(Boolean).join(", ");
  }

  notify(text: string, bad = false): void {
    clearTimeout(this.#toastTimer);
    this.toast = { text, bad };
    this.#toastTimer = setTimeout(() => (this.toast = null), bad ? 8000 : 3000);
  }

  /** Run a change, show problems, and reload. Returns whether it worked. */
  async change(action: (api: Api) => Promise<unknown>): Promise<boolean> {
    if (!this.api) return false;
    try {
      await action(this.api);
    } catch (error) {
      this.notify(describe(error), true);
      return false;
    }
    await this.load();
    return true;
  }

  #leave(): void {
    this.session = null;
    this.items = [];
    this.owners = [];
    this.prefixes = [];
    this.loadError = "";
  }

  #store(connections: Connection[]): void {
    this.connections = connections;
    localStorage.setItem(STORAGE_KEY, JSON.stringify(connections));
  }
}

export const app = new AppState();

export function describe(error: unknown): string {
  if (error instanceof ApiError) {
    const key = `error.${error.code}`;
    return hasText(key) ? t(key, { message: error.message }) : error.message;
  }
  if (error instanceof PrinterNotReadyError) {
    const { reason } = error;
    if (reason.kind === "printer-error") {
      return t("printerError", { errors: reason.errors.map((e) => t(e)).join(", ") });
    }
    return reason.loaded === 0 ? t("noTape") : t("wrongTape", { loaded: reason.loaded, expected: reason.expected });
  }
  const message = error instanceof Error ? error.message : String(error);
  return message.includes("did not answer") ? t("printerSilent") : message;
}

export function saveFile(name: string, content: Blob): void {
  const link = document.createElement("a");
  link.href = URL.createObjectURL(content);
  link.download = name;
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 10_000);
}
