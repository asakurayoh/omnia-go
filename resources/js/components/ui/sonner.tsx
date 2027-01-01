import { Toaster as Sonner, type ToasterProps } from 'sonner';
import { useColorMode } from '@/lib/color-mode';
import { useTranslate } from '@/lib/translate';
import { CircleCheckIcon, InfoIcon, TriangleAlertIcon, OctagonXIcon, Loader2Icon } from 'lucide-react';

const Toaster = ({ ...props }: ToasterProps) => {
    const colorMode = useColorMode();
    const t = useTranslate();

    return (
        <Sonner
            theme={colorMode}
            containerAriaLabel={t('Notifications')}
            position="top-right"
            richColors
            expand
            visibleToasts={4}
            gap={8}
            className="toaster group"
            icons={{
                success: <CircleCheckIcon className="size-4" />,
                info: <InfoIcon className="size-4" />,
                warning: <TriangleAlertIcon className="size-4" />,
                error: <OctagonXIcon className="size-4" />,
                loading: <Loader2Icon className="size-4 animate-spin" />,
            }}
            style={
                {
                    '--normal-bg': 'var(--popover)',
                    '--normal-text': 'var(--popover-foreground)',
                    '--normal-border': 'var(--border)',
                    '--border-radius': 'var(--radius)',
                    fontFamily: 'var(--font-sans)',
                } as React.CSSProperties
            }
            toastOptions={{
                closeButtonAriaLabel: t('Close'),
                classNames: {
                    toast: 'cn-toast',
                },
            }}
            {...props}
        />
    );
};

export { Toaster };
