import { Section } from "./Section";
import { motion } from "framer-motion";
import { ArrowRight, Send } from "lucide-react";

const PROJECTS = [
    {
        title: "Pully - The PR Manager",
        status: "Work in progress",
        description: "VSCode extension to manage Pull Requests from Github, Gitlab and Bitbucket, without leaving your code editor.",
        image: "https://images.unsplash.com/photo-1618401471353-b98afee0b2eb?w=800&q=80",
        link: "#"
    },
    {
        title: "Movies App",
        status: "Work Finished",
        description: "App to show movie list using React Native. Implemented to learn and practice the framework",
        image: "https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=800&q=80",
        link: "#"
    },
    {
        title: "Hectorzurga.com",
        status: "Work Finished",
        description: "Portfolio to showcase my professional profile to everyone on internet",
        image: "https://images.unsplash.com/photo-1461749280684-dccba630e2f6?w=800&q=80",
        link: "#"
    }
];

export const Projects = () => {
    return (
        <Section id="projects" className="bg-[#050511] pt-0">
            <div className="flex items-end justify-between mb-12">
                <div>
                    <h3 className="text-[#407BFF] font-medium mb-1 pl-1">My Last</h3>
                    <h2 className="text-4xl md:text-5xl font-bold font-display text-white">Projects</h2>
                </div>
                <a
                    href="#contact"
                    className="flex items-center gap-2 px-6 py-2 bg-white/10 hover:bg-white/20 text-white rounded-full transition-all text-sm font-medium backdrop-blur-sm border border-white/5"
                >
                    Let's Talk! <Send size={14} className="text-[#407BFF]" />
                </a>
            </div>

            <div className="space-y-8">
                {PROJECTS.map((project, index) => (
                    <motion.div
                        key={index}
                        initial={{ opacity: 0, y: 20 }}
                        whileInView={{ opacity: 1, y: 0 }}
                        viewport={{ once: true }}
                        transition={{ duration: 0.5, delay: index * 0.1 }}
                        className="group relative bg-[#0A0A1B] rounded-3xl p-4 md:p-6 flex flex-col md:flex-row gap-8 border border-white/5 hover:border-[#407BFF]/30 transition-all hover:bg-[#0F0F25]"
                    >
                        {/* Project Image */}
                        <div className="w-full md:w-[320px] h-48 rounded-2xl overflow-hidden shrink-0">
                            <img
                                src={project.image}
                                alt={project.title}
                                className="w-full h-full object-cover filter grayscale group-hover:grayscale-0 transition-all duration-500 scale-100 group-hover:scale-105"
                            />
                        </div>

                        {/* Content */}
                        <div className="flex-1 flex flex-col pt-2">
                            <div className="flex flex-wrap items-center gap-4 mb-3">
                                <h3 className="text-2xl font-bold text-white tracking-wide">{project.title}</h3>
                                <span className={`
                  px-4 py-1.5 text-xs font-medium rounded-full border 
                  ${project.status === 'Work in progress'
                                        ? 'bg-white/10 text-gray-300 border-white/10'
                                        : 'bg-[#407BFF]/10 text-[#407BFF] border-[#407BFF]/20'}
                `}>
                                    {project.status}
                                </span>
                            </div>

                            <p className="text-gray-400 leading-relaxed max-w-2xl mb-6">
                                {project.description}
                            </p>

                            <div className="mt-auto flex justify-end">
                                <a
                                    href={project.link}
                                    className="inline-flex items-center gap-2 px-6 py-2 rounded-full border border-white/20 text-white text-sm font-medium hover:bg-white/5 hover:border-white/40 transition-all group/btn"
                                >
                                    Know more <ArrowRight size={16} className="text-white group-hover/btn:translate-x-1 transition-transform" />
                                </a>
                            </div>
                        </div>
                    </motion.div>
                ))}
            </div>

            <div className="flex justify-center mt-12">
                <button className="px-8 py-3 rounded-full border border-white/20 text-white text-sm font-medium hover:bg-white/5 transition-all">
                    View More
                </button>
            </div>
        </Section>
    );
};
