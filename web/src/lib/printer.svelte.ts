import { PTouchPrinter, WebSerialTransport } from "ptouch-web";

/** The connected printer; stays connected while the user moves between views. */
class PrinterState {
  current = $state.raw<PTouchPrinter | null>(null);

  async connect(): Promise<void> {
    this.#use(await WebSerialTransport.request());
  }

  /** Quietly pick up a printer the user allowed earlier. */
  async reconnect(): Promise<void> {
    if (this.current) return;
    const transport = await WebSerialTransport.reconnect().catch(() => null);
    if (transport) this.#use(transport);
  }

  async disconnect(): Promise<void> {
    await this.current?.transport.close();
  }

  #use(transport: WebSerialTransport): void {
    transport.onClose = () => (this.current = null);
    this.current = new PTouchPrinter(transport);
  }
}

export const printer = new PrinterState();
