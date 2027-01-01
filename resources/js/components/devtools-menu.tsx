import { Link } from '@inertiajs/react';
import { ComponentIcon, MonitorIcon, MoonIcon, SunIcon, WrenchIcon } from 'lucide-react';
import { useState } from 'react';

import { Button, buttonVariants } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { type ColorMode, setColorMode, useColorMode } from '@/lib/color-mode';

const colorModes = [
    { value: 'system', label: 'System', Icon: MonitorIcon },
    { value: 'light', label: 'Light', Icon: SunIcon },
    { value: 'dark', label: 'Dark', Icon: MoonIcon },
] satisfies { value: ColorMode; label: string; Icon: typeof SunIcon }[];

export default function DevtoolsMenu({ mainDomain }: { mainDomain: boolean }) {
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
                {/* The page doesn't exist on the hosts of the spaces. */}
                {mainDomain && (
                    <Link
                        href="/_components"
                        className={buttonVariants({ variant: 'ghost', className: 'justify-start' })}
                        onClick={() => setOpen(false)}
                    >
                        <ComponentIcon data-icon="inline-start" />
                        Components
                    </Link>
                )}
            </PopoverContent>
        </Popover>
    );
}
