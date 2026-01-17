import { Section } from "./Section";
import { motion } from "framer-motion";

export const About = () => {
    return (
        <Section id="about" className="bg-gray-50 dark:bg-[#0a0e27]/50">
            <div className="grid md:grid-cols-2 gap-12 items-center">
                <motion.div
                    initial={{ opacity: 0, x: -50 }}
                    whileInView={{ opacity: 1, x: 0 }}
                    viewport={{ once: true }}
                    transition={{ duration: 0.6 }}
                >
                    <div className="relative group">
                        <div className="absolute -inset-1 bg-gradient-to-r from-primary-600 to-purple-600 rounded-2xl blur opacity-25 group-hover:opacity-75 transition duration-1000 group-hover:duration-200" />
                        <div className="relative bg-white dark:bg-[#1a1f3a] rounded-2xl overflow-hidden aspect-square flex items-center justify-center">
                            {/* Replace src with actual image */}
                            <span className="text-6xl">👨‍💻</span>
                        </div>
                    </div>
                </motion.div>

                <motion.div
                    initial={{ opacity: 0, x: 50 }}
                    whileInView={{ opacity: 1, x: 0 }}
                    viewport={{ once: true }}
                    transition={{ duration: 0.6, delay: 0.2 }}
                >
                    <h2 className="text-3xl md:text-4xl font-bold mb-6 font-display">
                        About <span className="text-primary-500">Me</span>
                    </h2>
                    <p className="text-gray-600 dark:text-gray-300 mb-6 leading-relaxed">
                        I'm a passionate developer with a keen eye for design and a love for clean code.
                        I specialize in building scalable web applications using modern frameworks like React, TypeScript, and Tailwind CSS.
                    </p>
                    <p className="text-gray-600 dark:text-gray-300 mb-8 leading-relaxed">
                        When I'm not coding, I'm likely exploring new technologies, contributing to open source, or gaming.
                        I believe in continuous learning and pushing the boundaries of what's possible on the web.
                    </p>

                    <div className="grid grid-cols-2 gap-6">
                        <div>
                            <h3 className="text-4xl font-bold text-primary-500 mb-2">2+</h3>
                            <p className="text-sm text-gray-500 dark:text-gray-400">Years Experience</p>
                        </div>
                        <div>
                            <h3 className="text-4xl font-bold text-purple-500 mb-2">10+</h3>
                            <p className="text-sm text-gray-500 dark:text-gray-400">Projects Completed</p>
                        </div>
                    </div>
                </motion.div>
            </div>
        </Section>
    );
};
