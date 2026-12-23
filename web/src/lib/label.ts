import { Bitmap, PRINT_DPI, TAPE_DOTS, dotsToMm, isTapeWidth } from "ptouch-web";
import type { Matrix } from "ptouch-web";
import QRCode from "qrcode";
import type { Item, LabelSettings } from "./api.ts";

/** One dot is 0.14 mm; phones cannot reliably read modules that small. */
const MIN_SCALE = 2;
/** Light border a scanner needs, in modules. */
const QUIET = 2;

export interface QrPlacement {
  matrix: Matrix;
  scale: number;
}

function qrMatrix(text: string, errorCorrectionLevel: "L" | "M" | "Q" | "H"): Matrix {
  const { modules } = QRCode.create(text, { errorCorrectionLevel });
  return { size: modules.size, get: (x, y) => Boolean(modules.get(y, x)) };
}

/**
 * The QR code with the biggest modules that fit on the tape, and as much error
 * correction as that size allows. Null if the tape is too narrow.
 */
export function placeQr(text: string, tape: number): QrPlacement | null {
  if (!isTapeWidth(tape)) return null;
  const printable = TAPE_DOTS[tape];
  // The printer cannot reach the tape's edges; that strip is part of the border.
  const physical = (tape / 25.4) * PRINT_DPI;
  const place = (level: "L" | "M" | "Q" | "H"): QrPlacement => {
    const matrix = qrMatrix(text, level);
    const scale = Math.floor(Math.min(printable / matrix.size, physical / (matrix.size + 2 * QUIET)));
    return { matrix, scale };
  };
  let best: QrPlacement | null = null;
  for (const level of ["H", "Q", "M"] as const) {
    const candidate = place(level);
    if (!best || candidate.scale > best.scale) best = candidate;
  }
  if (best!.scale < MIN_SCALE) best = place("L");
  return best!.scale >= MIN_SCALE ? best : null;
}

function wrap(ctx: CanvasRenderingContext2D, text: string, maxWidth: number, maxLines: number): string[] {
  const lines: string[] = [];
  let line = "";
  const words = text.split(/\s+/).filter(Boolean);
  for (const [i, word] of words.entries()) {
    const longer = line ? `${line} ${word}` : word;
    if (!line || ctx.measureText(longer).width <= maxWidth) {
      line = longer;
    } else if (lines.length === maxLines - 1) {
      line = [line, ...words.slice(i)].join(" ");
      break;
    } else {
      lines.push(line);
      line = word;
    }
  }
  if (line) lines.push(line);
  return lines.map((l) => {
    if (ctx.measureText(l).width <= maxWidth) return l;
    let end = l.length;
    while (end > 1 && ctx.measureText(`${l.slice(0, end)}…`).width > maxWidth) end--;
    return `${l.slice(0, end).trimEnd()}…`;
  });
}

/** Draw the label of an item exactly as it will be printed. Null if the QR code does not fit. */
export function renderLabel(item: Pick<Item, "code" | "description" | "url">, settings: LabelSettings): Bitmap | null {
  const qr = placeQr(item.url, settings.tape);
  if (!qr || !isTapeWidth(settings.tape)) return null;
  const height = TAPE_DOTS[settings.tape];
  const qrSize = qr.matrix.size * qr.scale;
  const border = 4 * qr.scale;
  const qrWidth = qrSize + 2 * border;

  const canvas = document.createElement("canvas");
  const ctx = canvas.getContext("2d", { willReadFrequently: true })!;
  const withDescription = settings.text === "description" && item.description !== "";
  const maxWidth = height * 2.5;
  let codeSize = Math.round(height * (withDescription ? 0.3 : 0.42));
  const codeFont = () => `700 ${codeSize}px system-ui, sans-serif`;
  const textSize = Math.round(height * 0.2);
  const textFont = `500 ${textSize}px system-ui, sans-serif`;

  let lines: { text: string; font: string; height: number }[] = [];
  if (settings.text !== "none") {
    ctx.font = codeFont();
    while (codeSize > 12 && ctx.measureText(item.code).width > maxWidth) {
      codeSize--;
      ctx.font = codeFont();
    }
    lines = [{ text: item.code, font: codeFont(), height: codeSize * 1.2 }];
    if (withDescription) {
      ctx.font = textFont;
      lines.push(...wrap(ctx, item.description, maxWidth, 2).map((text) => ({ text, font: textFont, height: textSize * 1.2 })));
    }
  }
  let textWidth = 0;
  for (const line of lines) {
    ctx.font = line.font;
    textWidth = Math.max(textWidth, Math.ceil(ctx.measureText(line.text).width));
  }

  canvas.width = qrWidth + (textWidth ? textWidth + border : 0);
  canvas.height = height;
  ctx.textBaseline = "middle";
  let y = (height - lines.reduce((sum, line) => sum + line.height, 0)) / 2;
  for (const line of lines) {
    ctx.font = line.font;
    ctx.fillText(line.text, qrWidth, y + line.height / 2);
    y += line.height;
  }
  const label = Bitmap.fromPixels(ctx.getImageData(0, 0, canvas.width, canvas.height));
  label.drawMatrix(qr.matrix, border, Math.floor((height - qrSize) / 2), qr.scale);
  return label;
}

export function drawBitmap(canvas: HTMLCanvasElement, bitmap: Bitmap): void {
  canvas.width = bitmap.width;
  canvas.height = bitmap.height;
  canvas.getContext("2d")!.putImageData(new ImageData(bitmap.toPixels(), bitmap.width, bitmap.height), 0, 0);
}

export function lengthMm(bitmap: Bitmap): number {
  return Math.round(dotsToMm(bitmap.width));
}
