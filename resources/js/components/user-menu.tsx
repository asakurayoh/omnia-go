import { Link, router } from '@inertiajs/react';
import { LogOutIcon, SettingsIcon, UserIcon } from 'lucide-react';

import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import type { Place } from '@/types/place';

export function UserMenu({ place }: { place: Place }) {
    return (
        <DropdownMenu>
            <DropdownMenuTrigger render={<Button variant="ghost" size="icon" aria-label="Your account" />}>
                <UserIcon />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="w-44">
                <DropdownMenuItem render={<Link href={`${place.path}/profile`} />}>
                    <UserIcon />
                    Profile
                </DropdownMenuItem>
                {place.isSpace && (
                    <DropdownMenuItem render={<Link href={`${place.path}/settings`} />}>
                        <SettingsIcon />
                        Settings
                    </DropdownMenuItem>
                )}
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={() => router.post(`${place.path}/sign-out`)}>
                    <LogOutIcon />
                    Sign out
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
