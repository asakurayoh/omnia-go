import { Link } from '@inertiajs/react';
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
import { useState } from 'react';

import type { DevtoolsLinks } from '@/components/devtools';
import { Button, buttonVariants } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { type ColorMode, setColorMode, useColorMode } from '@/lib/color-mode';

const colorModes = [
    { value: 'system', label: 'System', Icon: MonitorIcon },
    { value: 'light', label: 'Light', Icon: SunIcon },
    { value: 'dark', label: 'Dark', Icon: MoonIcon },
] satisfies { value: ColorMode; label: string; Icon: typeof SunIcon }[];

const row = buttonVariants({ variant: 'ghost', className: 'justify-start' });

export default function DevtoolsMenu({ links }: { links: DevtoolsLinks }) {
    const [open, setOpen] = useState(false);
    const colorMode = useColorMode();

    return (
        <Popover open={open} onOpenChange={setOpen}>
            <PopoverTrigger
                render={
                    <Button
                        variant="outline"
                        size="icon-lg"
                        className="fixed right-4 bottom-4 z-40 shadow-md"
                        aria-label="Devtools"
                    />
                }
            >
                <WrenchIcon />
            </PopoverTrigger>
            <PopoverContent side="top" align="end" sideOffset={8} className="w-44 gap-2 p-2" aria-label="Devtools">
                <ToggleGroup
                    aria-label="Color mode"
                    size="sm"
                    spacing={0.5}
                    className="w-full bg-muted p-0.5"
                    value={[colorMode]}
                    onValueChange={([mode]) => mode && setColorMode(mode as ColorMode)}
                >
                    {colorModes.map(({ value, label, Icon }) => (
                        <ToggleGroupItem
                            key={value}
                            value={value}
                            aria-label={label}
                            title={label}
                            className="flex-1 text-muted-foreground aria-pressed:bg-background aria-pressed:text-foreground aria-pressed:shadow-sm dark:aria-pressed:bg-input"
                        >
                            <Icon />
                        </ToggleGroupItem>
                    ))}
                </ToggleGroup>
                {/* On the host of a space, it leads to another one, where Inertia can't go. */}
                <a href={links.admin} className={row}>
                    <ShieldIcon data-icon="inline-start" />
                    Admin
                </a>
                {links.mailpit && (
                    <a href={links.mailpit} target="_blank" className={row} onClick={() => setOpen(false)}>
                        <MailIcon data-icon="inline-start" />
                        Mailpit
                        <ExternalLinkIcon className="ml-auto text-muted-foreground" />
                    </a>
                )}
                {links.components && (
                    <Link href={links.components} className={row} onClick={() => setOpen(false)}>
                        <ComponentIcon data-icon="inline-start" />
                        Components
                    </Link>
                )}
            </PopoverContent>
        </Popover>
    );
}
