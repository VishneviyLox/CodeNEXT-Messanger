export interface UserData {
    id: number;
    nickName: string;
    firstName: string;
    surName: string;
    avatar: string;
    birthDate: string;
    status?: string;
    is_online?: boolean;
    last_seen?: string;
}

export interface ProfileModalProps {
    user: UserData;
    onClose: () => void;
    onCopyNick: () => void;
    copied: boolean;
}