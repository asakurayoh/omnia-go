import { isValidElement } from 'react';
import { toast as sonner } from 'sonner';

const untilClosed = { duration: Infinity, closeButton: true };

const error: typeof sonner.error = (message, options) => sonner.error(message, { ...untilClosed, ...options });

// Sonner shows the errors of a promise itself, without calling `toast.error`.
const promise: typeof sonner.promise = (promised, data) => {
    if (data?.error === undefined) {
        return sonner.promise(promised, data);
    }

    const { error: shown } = data;

    return sonner.promise(promised, {
        ...data,
        error: async (reason: unknown) => {
            const result = typeof shown === 'function' ? await shown(reason) : shown;
            const hasOptions =
                typeof result === 'object' && result !== null && 'message' in result && !isValidElement(result);

            return { ...untilClosed, ...(hasOptions ? result : { message: result }) };
        },
    });
};

/** Sonner's `toast`, whose errors stay until the user closes them. */
export const toast: typeof sonner = Object.assign((...args: Parameters<typeof sonner>) => sonner(...args), sonner, {
    error,
    promise,
});
