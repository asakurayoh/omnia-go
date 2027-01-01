import { translateMessage, useLanguage } from '@/lib/translate';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

export default function Error({ error }: Props) {
    const language = useLanguage();

    return (
        <>
            <div className="flex min-h-dvh items-center justify-center bg-background px-6 text-foreground">
                <main className="flex items-center gap-4 text-muted-foreground">
                    <span className="border-r pr-4 text-lg font-medium text-foreground">{error.status}</span>
                    <p className="text-sm">{translateMessage(language, error.message)}</p>
                </main>
            </div>
        </>
    );
}
