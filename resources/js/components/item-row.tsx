import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { ItemName } from '@/components/item-name';
import { ItemThumbnail } from '@/components/item-thumbnail';
import type { ListedItem } from '@/types/item';

interface Props {
    item: ListedItem;
    /** The icon of its type. */
    icon: string;
    /** Its page. */
    href: string;
    /** What comes at the end of the row, or under the name on a narrow screen. */
    children?: ReactNode;
}

/** An item in a list, as a link to its page. */
export function ItemRow({ item, icon, href, children }: Props) {
    return (
        <Link
            href={href}
            className="group flex w-full min-w-0 items-center gap-3 rounded-lg px-4 py-3 outline-none focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset"
        >
            <ItemThumbnail icon={icon} src={item.thumbnail} className="size-10" />
            <div className="flex min-w-0 flex-1 flex-col gap-0.5 lg:flex-row lg:items-center lg:justify-between lg:gap-4">
                <ItemName name={item} />
                {children}
            </div>
        </Link>
    );
}
