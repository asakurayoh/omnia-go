import { Link, usePage } from '@inertiajs/react';
import { ChevronsUpDownIcon, LogOutIcon, UserIcon } from 'lucide-react';

import { accountLinks, signOut } from '@/lib/account-items';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { useTranslate } from '@/lib/translate';
import type { Account, Place } from '@/types/place';

/** The account menu of the desktop column, which opens above its button. */
export function UserMenu({ place }: { place: Place }) {
    const t = useTranslate();
    const { name, email } = usePage<{ account: Account }>().props.account;

    return (
        <DropdownMenu>
            <DropdownMenuTrigger
                render={
                    <Button
                        variant="ghost"
                        className="h-9 w-full justify-start gap-[8.5px] border-0 px-2.5 hover:bg-foreground/[0.04] aria-expanded:bg-foreground/[0.07] dark:hover:bg-foreground/[0.04] dark:aria-expanded:bg-foreground/[0.07]"
                    />
                }
            >
                <UserIcon />
                <span className="truncate">{name || email}</span>
                <ChevronsUpDownIcon className="ml-auto text-muted-foreground" />
            </DropdownMenuTrigger>
            {/* It rises from its button, rather than grow from a corner. */}
            <DropdownMenuContent
                side="top"
                className="data-closed:slide-out-to-bottom-2 data-open:zoom-in-100 data-closed:zoom-out-100"
            >
                {accountLinks(place).map(({ href, label, Icon }) => (
                    <DropdownMenuItem key={href} render={<Link href={href} />}>
                        <Icon />
                        {t(label)}
                    </DropdownMenuItem>
                ))}
                <DropdownMenuSeparator />
                <DropdownMenuItem onClick={() => signOut(place)}>
                    <LogOutIcon />
                    {t('Sign out')}
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}
