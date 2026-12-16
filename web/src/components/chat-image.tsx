"use client";

import * as React from "react";

import { ImageIcon, XIcon } from "lucide-react";

import { api } from "@/lib/api";

const SUPPORTED_IMAGE_RE = /\.(png|jpe?g|webp|gif)$/i;
const SUPPORTED_IMAGE_MIMES = new Set(["image/png", "image/jpeg", "image/webp", "image/gif"]);

export function isImageAttachment(att: { name?: string; content_type?: string }): boolean {
  if (att.content_type && SUPPORTED_IMAGE_MIMES.has(att.content_type.toLowerCase())) {
    return true;
  }
  return Boolean(att.name && SUPPORTED_IMAGE_RE.test(att.name));
}

// Module-level cache of authenticated object URLs so scrolling/re-rendering
// chat transcripts never re-fetches the same uploaded image.
const blobUrlCache = new Map<string, string>();
const inflightRequests = new Map<string, Promise<string>>();

function useAuthImageUrl(url?: string): { src: string | null; failed: boolean } {
  const [src, setSrc] = React.useState<string | null>(() => {
    if (!url) return null;
    if (url.startsWith("blob:") || url.startsWith("data:")) return url;
    return blobUrlCache.get(url) ?? null;
  });
  const [failed, setFailed] = React.useState(false);

  React.useEffect(() => {
    if (!url) {
      setSrc(null);
      return;
    }
    if (url.startsWith("blob:") || url.startsWith("data:")) {
      setSrc(url);
      setFailed(false);
      return;
    }
    const cached = blobUrlCache.get(url);
    if (cached) {
      setSrc(cached);
      setFailed(false);
      return;
    }
    let live = true;
    let p = inflightRequests.get(url);
    if (!p) {
      p = api.chatUploadBlobUrl(url).then((objUrl) => {
        blobUrlCache.set(url, objUrl);
        inflightRequests.delete(url);
        return objUrl;
      });
      p.catch(() => {
        inflightRequests.delete(url);
      });
      inflightRequests.set(url, p);
    }
    p.then(
      (objUrl) => {
        if (live) {
          setSrc(objUrl);
          setFailed(false);
        }
      },
      () => {
        if (live) setFailed(true);
      },
    );
    return () => {
      live = false;
    };
  }, [url]);

  return { src, failed };
}

export function ChatImageThumb({
  name,
  url,
  sizeLabel,
  compact,
  onRemove,
}: {
  name: string;
  url?: string;
  sizeLabel?: string;
  compact?: boolean;
  onRemove?: () => void;
}) {
  const { src, failed } = useAuthImageUrl(url);
  const dialogRef = React.useRef<HTMLDialogElement>(null);
  const pressedOutsideRef = React.useRef(false);

  function openLightbox() {
    if (!src) return;
    const dlg = dialogRef.current;
    if (dlg && !dlg.open) {
      dlg.showModal();
    }
  }

  function closeLightbox() {
    const dlg = dialogRef.current;
    if (dlg?.open) dlg.close();
  }

  function isPointerOutside(e: React.PointerEvent<HTMLDialogElement>, dlg: HTMLDialogElement) {
    const r = dlg.getBoundingClientRect();
    return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
  }

  const thumbClass = compact
    ? "h-14 w-14 rounded-md object-cover"
    : "max-h-48 max-w-[260px] rounded-lg object-cover";

  return (
    <div className="group relative inline-flex shrink-0">
      <button
        type="button"
        onClick={openLightbox}
        disabled={!src}
        title={sizeLabel ? `${name} (${sizeLabel})` : name}
        className="overflow-hidden rounded-lg border bg-muted/40 transition hover:opacity-90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:cursor-default"
      >
        {src ? (
          <img src={src} alt={name} className={thumbClass} loading="lazy" decoding="async" />
        ) : (
          <div
            className={
              compact
                ? "flex h-14 w-14 flex-col items-center justify-center gap-0.5 text-[10px] text-muted-foreground"
                : "flex h-24 w-32 flex-col items-center justify-center gap-1 px-2 text-xs text-muted-foreground"
            }
          >
            <ImageIcon className="size-4 shrink-0" />
            <span className="max-w-full truncate">{failed ? "Unavailable" : name}</span>
          </div>
        )}
      </button>
      {onRemove && (
        <button
          type="button"
          onClick={onRemove}
          aria-label={`Remove ${name}`}
          title="Remove"
          className="absolute -top-1.5 -right-1.5 flex size-5 items-center justify-center rounded-full border bg-background text-muted-foreground shadow-sm hover:text-foreground"
        >
          <XIcon className="size-3" />
        </button>
      )}
      <dialog
        ref={dialogRef}
        aria-label={`Preview ${name}`}
        {...({ closedby: "any" } as Record<string, string>)}
        onPointerDown={(e) => {
          const dlg = dialogRef.current;
          if (!dlg || "closedBy" in HTMLDialogElement.prototype) return;
          pressedOutsideRef.current = isPointerOutside(e, dlg);
        }}
        onPointerUp={(e) => {
          const dlg = dialogRef.current;
          if (!dlg || "closedBy" in HTMLDialogElement.prototype) return;
          if (pressedOutsideRef.current && isPointerOutside(e, dlg)) {
            dlg.close();
          }
          pressedOutsideRef.current = false;
        }}
        className="m-auto max-h-[90vh] max-w-[90vw] overflow-hidden rounded-xl border bg-background p-0 shadow-2xl overscroll-contain backdrop:bg-black/75 backdrop:overflow-hidden backdrop:overscroll-contain"
      >
        <div className="flex items-center justify-between gap-4 border-b px-4 py-2.5">
          <span className="truncate text-sm font-medium">
            {name}
            {sizeLabel ? <span className="ml-2 text-xs text-muted-foreground">{sizeLabel}</span> : null}
          </span>
          <button
            type="button"
            onClick={closeLightbox}
            aria-label="Close image preview"
            className="flex size-7 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
          >
            <XIcon className="size-4" />
          </button>
        </div>
        {src && (
          <div className="flex items-center justify-center bg-muted/20 p-3">
            <img src={src} alt={name} className="max-h-[80vh] max-w-[85vw] rounded object-contain" />
          </div>
        )}
      </dialog>
    </div>
  );
}
