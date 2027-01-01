import type { ReactNode } from 'react';

import { Card } from '@/components/ui/card';
import { Wordmark } from '@/components/wordmark';
import type { Place } from '@/types/place';

export function SignInLayout({ place, children }: { place: Place; children: ReactNode }) {
    return (
        <main className="flex min-h-dvh flex-col items-center justify-center gap-6 bg-background p-6 text-foreground">
            <div className="flex flex-col items-center gap-2 text-center">
                <Wordmark className="h-auto w-28" />
                <p className="max-w-sm text-sm wrap-anywhere text-muted-foreground">{place.name}</p>
            </div>
            <Card className="w-full max-w-sm">{children}</Card>
        </main>
    );
}
