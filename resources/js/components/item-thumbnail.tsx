import { useState } from 'react';

import { typeIcon } from '@/lib/type-icons';
import { cn } from '@/lib/utils';

interface Props {
    /** The icon of the type. */
    icon: string;
    /** The address of the image of the item, if it has one. */
    src?: string;
    className?: string;
}

/** The picture of an item: its image, cropped to the frame, or the icon of its type. */
export function ItemThumbnail({ icon, src, className }: Props) {
    const Icon = typeIcon(icon);
    const [failed, setFailed] = useState('');

    return (
        <span
            aria-hidden
            className={cn(
                'relative flex shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted text-muted-foreground',
                className,
            )}
        >
            {src && src !== failed ? (
                <img
                    src={src}
                    alt=""
                    loading="lazy"
                    decoding="async"
                    onError={() => setFailed(src)}
                    className="absolute inset-0 size-full object-cover"
                />
            ) : (
                <Icon className="size-2/5" />
            )}
        </span>
    );
}
