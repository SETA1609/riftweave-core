// A character's portrait made in the browser (FE_S08_20): see portrait.md.
import type { Portrait } from './characters';

/** The side of a stored portrait, in pixels, and the format it is stored in. */
export const PORTRAIT_SIZE = 256;
export const PORTRAIT_TYPE = 'image/webp';
/** The most base64 characters a portrait may hold: 256 KiB (common.json#/definitions/character). */
export const PORTRAIT_MAX_DATA = 349528;

/** Any image the browser decodes, cropped to its centre square and scaled to 256×256 WebP. */
export async function portraitFrom(image: Blob): Promise<Portrait> {
  const bitmap = await createImageBitmap(image);
  const canvas = new OffscreenCanvas(PORTRAIT_SIZE, PORTRAIT_SIZE);
  const context = canvas.getContext('2d');
  if (context === null) throw new Error('this browser cannot draw a portrait');
  const side = Math.min(bitmap.width, bitmap.height);
  context.drawImage(bitmap, (bitmap.width - side) / 2, (bitmap.height - side) / 2, side, side, 0, 0, PORTRAIT_SIZE, PORTRAIT_SIZE);
  bitmap.close();
  const blob = await canvas.convertToBlob({ type: PORTRAIT_TYPE, quality: 0.85 });
  if (blob.type !== PORTRAIT_TYPE) throw new Error('this browser cannot write WebP');
  const data = base64(new Uint8Array(await blob.arrayBuffer()));
  if (data.length > PORTRAIT_MAX_DATA) throw new Error('the portrait is over 256 KiB');
  return { media_type: PORTRAIT_TYPE, data };
}

/** A portrait as an image source, or null without one. */
export function portraitSource(portrait: Portrait | undefined): string | null {
  return portrait ? `data:${portrait.media_type};base64,${portrait.data}` : null;
}

/** Bytes in standard base64, a chunk at a time so a large image does not overflow the call stack. */
export function base64(bytes: Uint8Array): string {
  let text = '';
  for (let at = 0; at < bytes.length; at += 0x8000) text += String.fromCharCode(...bytes.subarray(at, at + 0x8000));
  return btoa(text);
}
