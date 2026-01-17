import { motion } from "framer-motion";
import { Github, Linkedin } from "lucide-react";
import Nu from "../assets/images/nu.png";

export const Hero = () => {
    return (
        <section id="home" className="relative min-h-screen pt-32 pb-0 flex items-center overflow-hidden bg-[#020617]">

            <div className="absolute inset-0 overflow-hidden pointer-events-none">
                <div className="absolute top-[-20%] right-[-10%] w-[800px] h-[800px] bg-blue-600/10 rounded-full blur-[120px] mix-blend-screen" />
                <div className="absolute bottom-[-20%] left-[-10%] w-[600px] h-[600px] bg-cyan-500/10 rounded-full blur-[100px] mix-blend-screen" />
                <div className="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-full h-full bg-[radial-gradient(circle_at_center,rgba(255,255,255,0.03)_1px,transparent_1px)] bg-[length:24px_24px] opacity-20" />
            </div>

            <div className="container mx-auto px-6 md:px-12 relative h-full flex flex-col justify-center">

                <div className="grid md:grid-cols-12 gap-12 mb-18 items-center relative">

                    {/* Text Content */}
                    <motion.div
                        initial={{ opacity: 0, x: -50 }}
                        animate={{ opacity: 1, x: 0 }}
                        transition={{ duration: 0.8 }}
                        className="md:col-span-7 pt-10"
                    >
                        {/* Social Icons - Top Left */}
                        <div className="flex items-center gap-4">
                            {[Github, Linkedin].map((Icon, idx) => (
                                <a key={idx} href="#" className="p-3 rounded-full bg-white/5 border border-white/10 text-slate-300 hover:text-white hover:bg-white/10 hover:border-cyan-500/50 transition-all transform hover:scale-110">
                                    <Icon size={22} />
                                </a>
                            ))}
                        </div>


                        <h1 className="text-5xl md:text-7xl font-bold text-white font-display leading-tight mb-2">
                            Web Developer
                        </h1>
                        <h2 className="text-2xl md:text-3xl font-bold text-[#407BFF] mb-8">
                            & Full-Stack Developer
                        </h2>

                        <p className="text-gray-300 max-w-lg text-base md:text-lg leading-relaxed">
                            Hi! I'm Hector, a Web Developer working as a Full-Stack Developer.
                            Always looking for problems to solve using code or just improving my workflow.
                        </p>
                    </motion.div>


                </div>
                {/* Massive Name Overlay at Bottom */}
                <div className="absolute bottom-0 left-0 w-full select-none pointer-events-none">
                    <div className="w-full px-6 md:px-12 relative">
                        <h1 className="name-text text-[6vw] font-bold font-display leading-[0.75] tracking-tighter flex items-end" data-name="Panuphong Nuntasiriwat">
                            Panuphong Nuntasiriwat
                        </h1>
                    </div>
                </div>

            </div>
            {/* Image - Positioned to interact with text depth */}
            <motion.div
                initial={{ opacity: 0, x: 50 }}
                animate={{ opacity: 1, x: 0 }}
                transition={{ duration: 0.8 }}
                className="absolute top-0 -bottom-[15vw] right-0 md:right-[5%] z-10 w-[90%] md:w-[45%] lg:w-[50%] max-w-screen h-screen"
            >
                {/* Blue Circle Background */}
                <div className="absolute -bottom-[20vw] left-[65%] -translate-x-1/2 w-[90%] aspect-square bg-[#2d4078] rounded-full blur-[2px] opacity-80" />

                {/* Profile Image */}
                <img
                    src={Nu}
                    alt="Panuphong Nuntasiriwat"
                    className="relative w-screen h-screen left-[12%] -bottom-[9vw] drop-shadow-2xl grayscale mask-image-gradient-b object-cover object-top"
                />
            </motion.div>

        </section>
    );
};
