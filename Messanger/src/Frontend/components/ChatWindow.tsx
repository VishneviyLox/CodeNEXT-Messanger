import { useState, useEffect, useRef } from 'react';
import { X, Send } from 'lucide-react';
import { type UserData } from '../types/userData';
import { type Message } from '../types/message';
import { formatLastSeen } from '../services/utils';
import { getMessagesWithPartner, sendMessage, markMessagesAsRead, getUserProfile } from '../services/authService';
import MessageBubble from './MessageBubble';
import ProfileModal from './ProfileModal';
import './styles/ChatWindow.css';

interface ChatWindowProps {
    partnerId: number;
    currentUser: UserData;
    onClose: () => void;
    onMessageSent?: (text: string) => void;
    onMarkAsRead?: (partnerId: number) => void;
}

export default function ChatWindow({ 
    partnerId, 
    currentUser,
    onClose,
    onMessageSent,
    onMarkAsRead
}: ChatWindowProps) {
    const [messages, setMessages] = useState<Message[]>([]);
    const [inputText, setInputText] = useState("");
    const [showProfileModal, setShowProfileModal] = useState(false);
    const [copied, setCopied] = useState(false);
    const messagesEndRef = useRef<HTMLDivElement>(null);
    
    const [partnerData, setPartnerData] = useState<{
        first_name: string;
        sur_name: string;
        nickname: string;
        avatar: string;
        is_online: boolean;
        last_seen: string;
    } | null>(null);

    const [fullPartnerProfile, setFullPartnerProfile] = useState<UserData | null>(null);

    // ✅ ОДИН useEffect вместо двух
    useEffect(() => {
        const loadData = async () => {
            try {
                const data = await getMessagesWithPartner(partnerId);
                
                setMessages(data.messages || []);
                
                if (data.partner) {
                    setPartnerData(data.partner);
                    
                    // Загружаем полный профиль для модала
                    try {
                        const profile = await getUserProfile(partnerId);
                        setFullPartnerProfile(profile);
                    } catch (err) {
                        console.error('Ошибка загрузки профиля:', err);
                        // Если не удалось загрузить полный профиль, используем данные из partner
                        setFullPartnerProfile({
                            id: partnerId,
                            firstName: data.partner.first_name,
                            surName: data.partner.sur_name,
                            nickName: data.partner.nickname,
                            avatar: data.partner.avatar,
                            birthDate: "",
                            status: "",
                            is_online: data.partner.is_online,
                            last_seen: data.partner.last_seen
                        });
                    }
                }

                await markMessagesAsRead(partnerId);
                if (onMarkAsRead) {
                    onMarkAsRead(partnerId);
                }
            } catch (error) {
                console.error('Ошибка загрузки:', error);
            }
        };
        loadData();
    }, [partnerId]);

    useEffect(() => {
        messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
    }, [messages]);

    const handleSend = async () => {
        if (!inputText.trim()) return;
        
        try {
            await sendMessage(currentUser.id, partnerId, inputText);
            
            if (onMessageSent) {
                onMessageSent(inputText);
            }
            
            setInputText("");
            const data = await getMessagesWithPartner(partnerId);
            setMessages(data.messages);
            if (data.partner) setPartnerData(data.partner);
            
        } catch (error) {
            console.error('Ошибка отправки:', error);
        }
    };

    const handleCopyNick = () => {
        if (partnerData) {
            navigator.clipboard.writeText(partnerData.nickname);
            setCopied(true);
            setTimeout(() => setCopied(false), 2000);
        }
    };

    const formatMessageDate = (dateString: string): string => {
        const date = new Date(dateString);
        const today = new Date();
        const yesterday = new Date(today);
        yesterday.setDate(yesterday.getDate() - 1);

        const d = new Date(date.getFullYear(), date.getMonth(), date.getDate());
        const t = new Date(today.getFullYear(), today.getMonth(), today.getDate());
        const y = new Date(yesterday.getFullYear(), yesterday.getMonth(), yesterday.getDate());

        if (d.getTime() === t.getTime()) return 'Сегодня';
        if (d.getTime() === y.getTime()) return 'Вчера';

        return date.toLocaleDateString('ru-RU', { 
            day: 'numeric', 
            month: 'long' 
        });
    };

    let lastRenderedDate = '';

    const displayName = partnerData ? `${partnerData.first_name} ${partnerData.sur_name}` : "Загрузка...";
    const displayAvatar = partnerData?.avatar || "";
    const isOnline = partnerData?.is_online || false;
    const lastSeen = partnerData?.last_seen;

    return (
        <>
            <div className="chat-view">
                <div className="chat-header">
                    <div className="chat-header-info" onClick={() => setShowProfileModal(true)} style={{ cursor: 'pointer' }}>
                        <img 
                            src={displayAvatar} 
                            alt="Avatar" 
                            className="chat-header-avatar"
                        />
                        <div className="chat-header-details">
                            <h3>{displayName}</h3>
                            <span className={`chat-status ${isOnline ? 'online' : 'offline'}`}>
                                {isOnline 
                                    ? "В сети" 
                                    : formatLastSeen(lastSeen)
                                }
                            </span>
                        </div>
                    </div>
                    <button className="close-chat-btn" onClick={onClose}>
                        <X size={20} />
                    </button>
                </div>

                <div className="messages-container">
                    {messages.map((msg) => {
                        const msgDate = new Date(msg.date).toLocaleDateString('ru-RU');
                        const showDivider = msgDate !== lastRenderedDate;
                        if (showDivider) {
                            lastRenderedDate = msgDate;
                        }

                        return (
                            <div key={msg.id}>
                                {showDivider && (
                                    <div className="message-date-divider">
                                        <span>{formatMessageDate(msg.date)}</span>
                                    </div>
                                )}
                                
                                <MessageBubble 
                                    message={msg} 
                                    isMyMessage={msg.from_user_id === currentUser.id}
                                    myAvatar={currentUser.avatar}
                                    partnerAvatar={displayAvatar}
                                />
                            </div>
                        );
                    })}
                    <div ref={messagesEndRef} />
                </div>

                <div className="chat-input-area">
                    <input 
                        type="text" 
                        value={inputText}
                        onChange={(e) => setInputText(e.target.value)}
                        onKeyDown={(e) => e.key === 'Enter' && handleSend()}
                        placeholder="Напишите сообщение..."
                    />
                    <button onClick={handleSend} disabled={!inputText.trim()}>
                        <Send size={18} />
                    </button>
                </div>
            </div>

            {/* Модал профиля партнёра */}
            {showProfileModal && fullPartnerProfile && (
                <ProfileModal
                    user={fullPartnerProfile}
                    onClose={() => setShowProfileModal(false)}
                    onCopyNick={handleCopyNick}
                    copied={copied}
                    isEditable={false}
                />
            )}
        </>
    );
};