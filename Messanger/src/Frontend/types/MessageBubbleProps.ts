import {type Message } from "./message";

export interface MessageBubbleProps {
    message: Message;
    isMyMessage: boolean;
    isRead?: boolean;
    myAvatar?: string;      
    partnerAvatar?: string; 
}