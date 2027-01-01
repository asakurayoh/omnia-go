import { CopyIcon } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';

import { useTranslate } from '@/lib/translate';

/** A name that a click copies to the clipboard. */
export function CopyName({ name }: { name: string }) {
    const t = useTranslate();
    const [copied, setCopied] = useState(false);
    const timer = useRef<number>(undefined);
    const mounted = useRef(true);

    useEffect(() => {
        mounted.current = true;

        return () => {
            mounted.current = false;
            window.clearTimeout(timer.current);
        };
    }, []);

    async function copy() {
        try {
            await navigator.clipboard.writeText(name);
        } catch {
            // The browser refused, or has no clipboard: the name can still be typed.
            return;
        }

        // The dialog may have closed while the browser was copying.
        if (!mounted.current) {
            return;
        }

        window.clearTimeout(timer.current);
        setCopied(true);
        timer.current = window.setTimeout(() => setCopied(false), 1500);
    }

    return (
        <span className="relative inline-flex max-w-full">
            <button
                type="button"
                onClick={() => void copy()}
                className="inline-flex max-w-full cursor-pointer items-center gap-1.5 rounded-sm bg-muted px-1.5 py-0.5 text-left outline-none hover:bg-foreground/10 focus-visible:ring-3 focus-visible:ring-ring/50"
            >
                <span className="min-w-0 whitespace-pre-wrap">{name}</span>
                <span className="sr-only">{t('(copy)')}</span>
                <CopyIcon aria-hidden className="size-3 shrink-0 text-muted-foreground" />
            </button>
            {/* Always there, so that screen readers announce what appears in it. */}
            <span role="status" className="absolute bottom-full left-1/2 mb-1.5 -translate-x-1/2">
                {copied && (
                    <span className="block animate-in rounded-md bg-foreground px-2 py-1 text-xs whitespace-nowrap text-background fade-in-0 zoom-in-95">
                        {t('Copied!')}
                    </span>
                )}
            </span>
        </span>
    );
}
