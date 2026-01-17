import { Section } from "./Section";
import { Linkedin, Dribbble, Twitter } from "lucide-react";

export const Contact = () => {
    return (
        <Section id="contact" className="bg-[#050511] pt-0 pb-10">
            <div className="bg-[#0A0A1B] rounded-[3rem] p-6 md:p-12 border border-white/5 flex flex-col md:flex-row gap-12 overflow-hidden relative">

                {/* Left Side - Image/Profile */}
                <div className="md:w-1/3 relative min-h-[300px] md:min-h-full rounded-3xl overflow-hidden">
                    <img
                        src="https://images.unsplash.com/photo-1507003211169-0a1dd7228f2d?w=800&q=80"
                        alt="Contact Profile"
                        className="absolute inset-0 w-full h-full object-cover filter grayscale hover:grayscale-0 transition-all duration-500"
                    />
                </div>

                {/* Right Side - Form */}
                <div className="md:w-2/3">
                    <div className="mb-8">
                        <p className="text-[#407BFF] text-sm uppercase tracking-wider mb-2">Anytime & Anywhere</p>
                        <h2 className="text-4xl md:text-5xl font-bold text-white font-display">Let's Have a Call!!</h2>
                    </div>

                    <form className="space-y-4 max-w-lg">
                        <input
                            type="text"
                            placeholder="Tell us your name"
                            className="w-full bg-[#0F0F25] border border-white/5 rounded-xl px-6 py-4 text-white placeholder-white/20 focus:outline-none focus:border-[#407BFF]/50 transition-colors"
                        />
                        <input
                            type="email"
                            placeholder="Enter your email address"
                            className="w-full bg-[#0F0F25] border border-white/5 rounded-xl px-6 py-4 text-white placeholder-white/20 focus:outline-none focus:border-[#407BFF]/50 transition-colors"
                        />
                        <textarea
                            rows={3}
                            placeholder="Write your message here..."
                            className="w-full bg-[#0F0F25] border border-white/5 rounded-xl px-6 py-4 text-white placeholder-white/20 focus:outline-none focus:border-[#407BFF]/50 transition-colors resize-none"
                        />

                        <button className="w-full bg-[#407BFF] hover:bg-blue-600 text-white font-bold py-4 rounded-xl transition-all shadow-lg hover:shadow-blue-500/25 mt-4">
                            Submit
                        </button>
                    </form>

                    <div className="mt-12 flex gap-4 justify-center md:justify-start">
                        {[Linkedin, Dribbble, Twitter].map((Icon, i) => (
                            <a key={i} href="#" className="w-10 h-10 bg-white rounded-full flex items-center justify-center text-gray-900 hover:scale-110 transition-transform">
                                <Icon size={18} />
                            </a>
                        ))}
                    </div>
                </div>
            </div>

            {/* Simple Copyright Footer integrated directly */}
            <div className="text-center mt-12">
                <div className="w-10 h-10 bg-[#407BFF] rounded-full flex items-center justify-center text-white font-bold mx-auto mb-4">H7</div>
                <p className="text-gray-500 text-xs">Copyright © 2026. All rights reserved.</p>
            </div>
        </Section>
    );
};
