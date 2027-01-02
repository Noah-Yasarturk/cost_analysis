"use client";

import { ChangeEvent, useRef, useState } from "react";
import "../button.css"
import { LuArrowRight } from "react-icons/lu";


interface SelectedFile {
    pdfFileDataHandler: (dataPassed: File) => void;
}

export function UploadFileButton(p: SelectedFile) {
    const fileInputRef = useRef<HTMLInputElement>(null);
    const [selectedFile, setSelectedFile] = useState<File | null>(null);

    const handleButtonClick = () => {
        fileInputRef.current?.click();
    }

    const handleFileChange = (event: ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0] ?? null;
        setSelectedFile(file);
        if (file) p.pdfFileDataHandler(file)
        // Reset event input
        event.target.value = '';
    }

    const [isHovered, setIsHovered] = useState(false);

    return (
        <div id="uploadFileButtonParent" style={{
            display: "flex",
            flexDirection: "column",
            width: "50%",
            padding: "1rem",
        }}>
            {/* Hidden native file input */}
            <input
                type="file"
                ref={fileInputRef}
                onChange={handleFileChange}
                accept=".pdf"
                style={{ display: 'none' }}
            />

            {/* File selection button */}
            <button type="button" className="fileSelector" onClick={handleButtonClick}
                onMouseEnter={() => setIsHovered(true)}
                onMouseLeave={() => setIsHovered(false)}
            >
                {selectedFile ? 'Change File' : 'Select File'}
            </button>


            {/* Display selected file  */}
            <div id="whatFileIsSelected" style={{
                "padding": "0.5rem",
                textAlign: "center"
            }}>
                {selectedFile && <p>Selected: {selectedFile.name}</p>}
            </div>

            {/* Once file selected, click to begin categorization */}
            {selectedFile && <button className="goNext">Categorize<LuArrowRight/></button>}


        </div>
    );
}