export const Footer = () => {
    return (
        <footer className="bg-white dark:bg-[#030014] py-8 border-t border-gray-100 dark:border-gray-800">
            <div className="container mx-auto px-6 text-center">
                <p className="text-gray-600 dark:text-gray-400 text-sm">
                    © {new Date().getFullYear()} Portfolio. All rights reserved.
                </p>
                <p className="text-gray-400 dark:text-gray-600 text-xs mt-2">
                    Made with React, Tailwind CSS, and Framer Motion
                </p>
            </div>
        </footer>
    );
};
