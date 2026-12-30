"use client";

import { ChangeEvent, useRef, useState } from "react";
import "../button.css"

export function UploadFileButton() {
    const fileInputRef = useRef<HTMLInputElement>(null);
    const [selectedFile, setSelectedFile] = useState<File | null>(null);

    const handleButtonClick = () => {
        fileInputRef.current?.click();
    }

    const handleFileChange = (event: ChangeEvent<HTMLInputElement>) => {
        const file = event.target.files?.[0] ?? null;
        setSelectedFile(file);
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

            {/* Custom UI trigger */}
            <button type="button" className="fileSelector" onClick={handleButtonClick}
                onMouseEnter={() => setIsHovered(true)}
                onMouseLeave={() => setIsHovered(false)}
            >
                {selectedFile ? 'Change File' : 'Select File'}
            </button>


            {/* File name  */}
            <div id="whatFileIsSelected" style={{
                "padding": "0.5rem",
                textAlign: "center"
            }}>
                {selectedFile && <p>Selected: {selectedFile.name}</p>}
            </div>

            {/* Once file selected, click to begin categorization */}
            {selectedFile && <button>Categorize</button>}


        </div>
    );
}