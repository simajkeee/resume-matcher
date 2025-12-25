import { z } from 'zod';

export const emailSchema = z.string().email("Please enter a valid email address");

export const passwordSchema = z.string()
    .min(8, "Password must be at least 8 characters")
    .regex(/[A-Z]/, "One uppercase letter required")
    .regex(/[A-Z]/, "One uppercase letter required")
    .regex(/[!@#$%^&*(),.?":{}|<>]/, "One symbol required");

export const getPasswordCriteria = (val: string | undefined) => {
    const value = val || '';
    return {
        length: value.length >= 8,
        upper: /[A-Z]/.test(value),
        symbol: /[!@#$%^&*(),.?":{}|<>]/.test(value)
    }
}
