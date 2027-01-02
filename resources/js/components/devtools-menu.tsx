import { Link, router } from '@inertiajs/react';
import {
    ComponentIcon,
    ExternalLinkIcon,
    MailIcon,
    MonitorIcon,
    MoonIcon,
    ShieldIcon,
    SunIcon,
    WrenchIcon,
} from 'lucide-react';
import { useEffect, useState } from 'react';

import type { DevtoolsAddresses } from '@/components/devtools';
import { Button, buttonVariants } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { type ColorMode, setColorMode, useColorMode } from '@/lib/color-mode';
import { segment } from '@/lib/styles';
import { type Language, languages } from '@/lib/translate';
import { useLanguageChoice } from '@/lib/use-language-choice';

const colorModes = [
    { value: 'system', label: 'System', Icon: MonitorIcon },
    { value: 'light', label: 'Light', Icon: SunIcon },
    { value: 'dark', label: 'Dark', Icon: MoonIcon },
] satisfies { value: ColorMode; label: string; Icon: typeof SunIcon }[];

const row = buttonVariants({ variant: 'ghost', className: 'justify-start' });

export default function DevtoolsMenu({
    layer,
    addresses,
    language,
}: {
    /** The element that holds the menu. */
    layer: HTMLElement;
    addresses: DevtoolsAddresses;
    language: Language;
}) {
    const [open, setOpen] = useState(false);
    const colorMode = useColorMode();
    const [shownLanguage, chooseLanguage] = useLanguageChoice(language, addresses.language, () =>
        // The back button must not show the pages in the previous language. Not from the server: the
        // welcome page and the admin, which share a language, have separate sessions.
        router.clearHistory(),
    );

    // An open dialog keeps the Tab key to itself.
    useEffect(() => {
        function toggle(event: KeyboardEvent) {
            if (event.ctrlKey && event.key === '.') {
                event.preventDefault();
                setOpen((current) => !current);
            }
        }
        document.addEventListener('keydown', toggle);

        return () => document.removeEventListener('keydown', toggle);
    }, []);

    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger
                render={
                    <Button
                        variant="outline"
                        size="icon-lg"
                        className="fixed right-4 bottom-4 shadow-md"
                        aria-label="Devtools"
                        aria-keyshortcuts="Control+."
                        title="Devtools (Ctrl + .)"
                    />
                }
            >
                <WrenchIcon />
            </PopoverTrigger>
            <PopoverContent
                container={layer}
                side="top"
                align="end"
                sideOffset={8}
                className="w-44 gap-2 p-2"
                aria-label="Devtools"
            >
                <ToggleGroup
                    aria-label="Color mode"
                    size="sm"
                    spacing={0.5}
                    className="w-full bg-muted p-0.5"
                    value={[colorMode]}
                    onValueChange={([mode]) => mode && setColorMode(mode as ColorMode)}
                >
                    {colorModes.map(({ value, label, Icon }) => (
                        <ToggleGroupItem key={value} value={value} aria-label={label} title={label} className={segment}>
                            <Icon />
                        </ToggleGroupItem>
                    ))}
                </ToggleGroup>
                <ToggleGroup
                    aria-label="Language"
                    size="sm"
                    spacing={0.5}
                    className="w-full bg-muted p-0.5"
                    value={[shownLanguage]}
                    onValueChange={([next]) => next && chooseLanguage(next as Language)}
                >
                    {languages.map(({ value, label }) => (
                        <ToggleGroupItem key={value} value={value} aria-label={label} title={label} className={segment}>
                            {value.toUpperCase()}
                        </ToggleGroupItem>
                    ))}
                </ToggleGroup>
                {/* On the host of a space, it leads to another one, where Inertia can't go. */}
                <a href={addresses.admin} className={row}>
                    <ShieldIcon data-icon="inline-start" />
                    Atrium
                </a>
                {addresses.mailpit && (
                    <a href={addresses.mailpit} target="_blank" className={row} onClick={() => setOpen(false)}>
                        <MailIcon data-icon="inline-start" />
                        Mailpit
                        <ExternalLinkIcon className="ml-auto text-muted-foreground" />
                    </a>
                )}
                {addresses.components && (
                    <Link href={addresses.components} className={row} onClick={() => setOpen(false)}>
                        <ComponentIcon data-icon="inline-start" />
                        Components
                    </Link>
                )}
            </PopoverContent>
        </Popover>
    );
}
