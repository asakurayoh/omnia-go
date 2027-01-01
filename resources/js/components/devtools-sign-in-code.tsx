import { router } from '@inertiajs/react';
import { KeyRoundIcon } from 'lucide-react';
import { useEffect, useState } from 'react';

import { Button } from '@/components/ui/button';

/** Shows the code of the "Check your email" page, as Mailpit received it. */
export default function DevtoolsSignInCode({ url }: { url: string }) {
    const [code, setCode] = useState('');

    useEffect(() => {
        let request = new AbortController();
        let timer: number | undefined;

        async function poll(signal: AbortSignal) {
            if (!document.hidden) {
                try {
                    const response = await fetch(url, {
                        // Keeps the session from taking this address for the last page seen.
                        headers: { Accept: 'application/json', 'X-Requested-With': 'XMLHttpRequest' },
                        redirect: 'manual',
                        signal,
                    });
                    const body = response.ok ? ((await response.json()) as { code: string }) : { code: '' };
                    setCode(body.code);
                } catch {
                    if (!signal.aborted) {
                        setCode('');
                    }
                }
            }
            if (!signal.aborted) {
                timer = window.setTimeout(() => void poll(signal), 1500);
            }
        }

        function stop() {
            request.abort();
            window.clearTimeout(timer);
        }

        function start() {
            stop();
            request = new AbortController();
            void poll(request.signal);
        }

        // A request that overlaps a visit could bring back the session that the visit replaces.
        const stopOnStart = router.on('start', stop);
        const stopOnFinish = router.on('finish', start);
        start();

        return () => {
            stopOnStart();
            stopOnFinish();
            stop();
        };
    }, [url]);

    function fill() {
        const field = document.querySelector<HTMLInputElement>('#code');
        if (!field) {
            return;
        }
        // React ignores a value set on the element itself: only the native setter reaches the field's state.
        Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(field, code);
        field.dispatchEvent(new Event('input', { bubbles: true }));
        field.focus();
    }

    return (
        <>
            <div role="status" className="sr-only">
                {code && `Sign-in code ${code} received`}
            </div>
            {code && (
                <Button
                    variant="outline"
                    size="lg"
                    className="fixed right-16 bottom-4 z-40 gap-2 font-mono tracking-widest shadow-md"
                    aria-label={`Use the code ${code}`}
                    onClick={fill}
                >
                    <KeyRoundIcon className="text-muted-foreground" />
                    {code}
                </Button>
            )}
        </>
    );
}
