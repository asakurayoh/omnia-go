import { CopyIcon, MoreHorizontalIcon, PencilIcon, PlusIcon, Share2Icon, Trash2Icon } from 'lucide-react';
import { type ReactNode, useId } from 'react';
import { toast } from 'sonner';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Toaster } from '@/components/ui/sonner';

function Section({ title, children }: { title: string; children: ReactNode }) {
    const id = useId();

    return (
        <section aria-labelledby={id} className="flex flex-col gap-4 border-t pt-6">
            <h2 id={id} className="text-lg font-medium">
                {title}
            </h2>
            {children}
        </section>
    );
}

export default function Components() {
    return (
        <div className="min-h-screen bg-background text-foreground">
            <main className="mx-auto flex max-w-2xl flex-col gap-8 px-4 py-8 sm:px-6">
                <h1 className="text-2xl font-semibold">Components</h1>

                <Section title="Button">
                    <div className="flex flex-wrap items-center gap-2">
                        <Button>Default</Button>
                        <Button variant="outline">Outline</Button>
                        <Button variant="secondary">Secondary</Button>
                        <Button variant="ghost">Ghost</Button>
                        <Button variant="destructive">Destructive</Button>
                        <Button variant="link">Link</Button>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button size="xs">Extra small</Button>
                        <Button size="sm">Small</Button>
                        <Button size="default">Default size</Button>
                        <Button size="lg">Large</Button>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button size="icon-xs" aria-label="Add (extra small)">
                            <PlusIcon />
                        </Button>
                        <Button size="icon-sm" aria-label="Add (small)">
                            <PlusIcon />
                        </Button>
                        <Button size="icon" aria-label="Add">
                            <PlusIcon />
                        </Button>
                        <Button size="icon-lg" aria-label="Add (large)">
                            <PlusIcon />
                        </Button>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                        <Button>
                            <PlusIcon data-icon="inline-start" />
                            With icon
                        </Button>
                        <Button disabled>Disabled</Button>
                    </div>
                </Section>

                <Section title="Input and Label">
                    <div className="flex flex-col gap-2">
                        <Label htmlFor="name">Name</Label>
                        <Input id="name" placeholder="Vintage camera" />
                    </div>
                    <div className="group flex flex-col gap-2" data-disabled="true">
                        <Label htmlFor="reference">Reference (disabled)</Label>
                        <Input id="reference" defaultValue="REF-001" disabled />
                    </div>
                    <div className="flex flex-col gap-2">
                        <Label htmlFor="email">Email</Label>
                        <Input
                            id="email"
                            type="email"
                            defaultValue="collector@"
                            aria-invalid
                            aria-describedby="email-error"
                        />
                        <p id="email-error" className="text-sm text-destructive">
                            Enter a complete email address.
                        </p>
                    </div>
                </Section>

                <Section title="Card">
                    <Card>
                        <CardHeader>
                            <CardTitle>
                                <h3>Vinyl records</h3>
                            </CardTitle>
                            <CardDescription>A collection of 42 items.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <p>The last item was added this week.</p>
                        </CardContent>
                        <CardFooter className="flex-wrap justify-end gap-2">
                            <Button variant="outline">Share</Button>
                            <Button>Open</Button>
                        </CardFooter>
                    </Card>
                </Section>

                <Section title="Dialog">
                    <Dialog>
                        <DialogTrigger render={<Button variant="outline" className="self-start" />}>
                            Open dialog
                        </DialogTrigger>
                        <DialogContent>
                            <DialogHeader>
                                <DialogTitle>Archive this collection?</DialogTitle>
                                <DialogDescription>You can restore it later.</DialogDescription>
                            </DialogHeader>
                            <DialogFooter>
                                <DialogClose render={<Button variant="outline" />}>Cancel</DialogClose>
                                <DialogClose render={<Button />}>Confirm</DialogClose>
                            </DialogFooter>
                        </DialogContent>
                    </Dialog>
                </Section>

                <Section title="Dropdown menu">
                    <DropdownMenu>
                        <DropdownMenuTrigger
                            render={
                                <Button
                                    variant="outline"
                                    size="icon"
                                    className="self-start"
                                    aria-label="Item actions"
                                />
                            }
                        >
                            <MoreHorizontalIcon />
                        </DropdownMenuTrigger>
                        <DropdownMenuContent className="w-40">
                            <DropdownMenuItem>
                                <PencilIcon />
                                Edit
                            </DropdownMenuItem>
                            <DropdownMenuItem>
                                <CopyIcon />
                                Duplicate
                            </DropdownMenuItem>
                            <DropdownMenuItem>
                                <Share2Icon />
                                Share
                            </DropdownMenuItem>
                            <DropdownMenuSeparator />
                            <DropdownMenuItem variant="destructive">
                                <Trash2Icon />
                                Delete
                            </DropdownMenuItem>
                        </DropdownMenuContent>
                    </DropdownMenu>
                </Section>

                <Section title="Notification">
                    <div className="flex flex-wrap gap-2">
                        <Button variant="outline" onClick={() => toast.success('Item saved.')}>
                            Success
                        </Button>
                        <Button variant="outline" onClick={() => toast.info('A new version is available.')}>
                            Info
                        </Button>
                        <Button variant="outline" onClick={() => toast.warning('Your storage is almost full.')}>
                            Warning
                        </Button>
                        <Button variant="outline" onClick={() => toast.error('The item could not be saved.')}>
                            Error
                        </Button>
                    </div>
                </Section>
            </main>
            <Toaster />
        </div>
    );
}
