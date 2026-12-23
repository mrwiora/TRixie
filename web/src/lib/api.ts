import type { Access } from "./pairing.ts";

export interface LabelSettings {
  tape: number;
  halfCut: boolean;
  text: "none" | "code" | "description";
}
export interface Workspace {
  id: string;
  name: string;
  label: LabelSettings;
}
export interface Session {
  workspace: Workspace;
  keyId: string;
  publicUrl: string;
  version: string;
}
export type Channel = "email" | "call" | "sms" | "whatsapp";
export interface Owner {
  id: string;
  name: string;
  email: string;
  phone: string;
  channels: Channel[];
}
export interface Item {
  id: string;
  code: string;
  description: string;
  ownerIds: string[];
  createdAt: string;
  printedAt: string | null;
  url: string;
}
export interface ItemInput {
  code: string;
  prefix: string;
  description: string;
  ownerIds: string[];
}
export interface Prefix {
  name: string;
  next: number;
}
export interface AccessKey {
  id: string;
  name: string;
  createdAt: string;
}

export class ApiError extends Error {
  readonly code: string;
  constructor(code: string, message: string) {
    super(message);
    this.code = code;
  }
}

/** The API of one server, opened with one access key. */
export class Api {
  readonly access: Access;
  constructor(access: Access) {
    this.access = access;
  }

  session = () => this.#call<Session>("GET", "session");
  saveWorkspace = (name: string, label: LabelSettings) =>
    this.#call<Workspace>("PUT", "workspace", { name, label });
  export = () => this.#call<unknown>("GET", "export");

  items = () => this.#call<Item[]>("GET", "items");
  saveItem = (id: string | null, input: ItemInput) =>
    id ? this.#call<Item>("PUT", `items/${id}`, input) : this.#call<Item>("POST", "items", input);
  deleteItem = (id: string) => this.#call<void>("DELETE", `items/${id}`);
  async markPrinted(ids: string[], printed: boolean): Promise<void> {
    for (let i = 0; i < ids.length; i += 100) {
      await this.#call<void>("POST", "printed", { ids: ids.slice(i, i + 100), printed });
    }
  }

  owners = () => this.#call<Owner[]>("GET", "owners");
  saveOwner = (owner: Owner) =>
    owner.id
      ? this.#call<Owner>("PUT", `owners/${owner.id}`, owner)
      : this.#call<Owner>("POST", "owners", owner);
  deleteOwner = (id: string) => this.#call<void>("DELETE", `owners/${id}`);

  prefixes = () => this.#call<Prefix[]>("GET", "prefixes");
  createPrefix = (name: string) => this.#call<Prefix>("POST", "prefixes", { name });
  deletePrefix = (name: string) => this.#call<void>("DELETE", `prefixes/${encodeURIComponent(name)}`);

  keys = () => this.#call<AccessKey[]>("GET", "keys");
  createKey = (name: string) => this.#call<AccessKey & { pairingLink: string }>("POST", "keys", { name });
  deleteKey = (id: string) => this.#call<void>("DELETE", `keys/${id}`);

  async #call<T>(method: string, path: string, body?: unknown): Promise<T> {
    let response: Response;
    try {
      response = await fetch(`${this.access.server}/api/${path}`, {
        method,
        headers: {
          Authorization: `Bearer ${this.access.secret}`,
          ...(body === undefined ? {} : { "Content-Type": "application/json" }),
        },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch {
      throw new ApiError("offline", "The server cannot be reached");
    }
    if (response.status === 204) return undefined as T;
    const result = await response.json().catch(() => null);
    if (response.ok && result !== null) return result as T;
    throw new ApiError(result?.code ?? "internal", result?.message ?? `HTTP ${response.status}`);
  }
}
