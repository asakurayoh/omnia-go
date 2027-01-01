import { FlashToaster } from '../components/flash-toaster';
import { Wordmark } from '../components/wordmark';
import { useTranslate } from '../lib/translate';

export default function Welcome() {
    const t = useTranslate();
    return (
        <>
            <main className="flex min-h-dvh flex-col items-center justify-center gap-4 bg-white p-6 text-center text-[#18181b] dark:bg-[#18181b] dark:text-[#fafafa]">
                <h1 className="w-full max-w-[150px] sm:max-w-[200px]">
                    <Wordmark className="h-auto w-full" />
                </h1>
                <p className="text-sm sm:text-base">{t('Manage your collection of everything.')}</p>
            </main>
            <FlashToaster />
        </>
    );
}
