
const API_URL = 'http://localhost:8080/api';

export const formatLastSeen = (dateString: string | undefined): string => {
    if (!dateString) return "Был(а) давно";

    const lastSeen = new Date(dateString);
    const now = new Date();
    
    // Сбрасываем время для сравнения
    const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
    const yesterday = new Date(today);
    yesterday.setDate(yesterday.getDate() - 1);
    
    const lastSeenDate = new Date(lastSeen.getFullYear(), lastSeen.getMonth(), lastSeen.getDate());

    // Получаем время
    const timeStr = lastSeen.toLocaleTimeString('ru-RU', { 
        hour: '2-digit', 
        minute: '2-digit' 
    });

    if (lastSeenDate.getTime() === today.getTime()) {
        return `был(а) сегодня в ${timeStr}`;
    } 
    
    if (lastSeenDate.getTime() === yesterday.getTime()) {
        return `был(а) вчера в ${timeStr}`;
    }

    const dateStr = lastSeen.toLocaleDateString('ru-RU', { 
        day: 'numeric', 
        month: 'long' 
    });
    
    return `был(а) ${dateStr} в ${timeStr}`;
};

export const markMessagesAsRead = async (partnerId: number) => {
    const token = localStorage.getItem('authToken');
    await fetch(`${API_URL}/messages/read?partner_id=${partnerId}`, {
        method: 'POST',
        headers: { 'Authorization': `Bearer ${token}` }
    });
};