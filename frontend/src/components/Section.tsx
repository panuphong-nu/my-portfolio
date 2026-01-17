import type { ReactNode } from 'react';

interface SectionProps {
    id: string;
    className?: string;
    children: ReactNode;
}

export const Section = ({ id, className = '', children }: SectionProps) => {
    return (
        <section id={id} className={`py-20 md:py-32 px-6 md:px-12 relative overflow-hidden ${className}`}>
            <div className="container mx-auto px-6 md:px-12 relative z-10">
                {children}
            </div>
        </section>
    );
};
