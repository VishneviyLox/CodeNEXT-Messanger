import {type UserData } from "./userData";

export interface ProfileModalProps {
    user: UserData;
    onClose: () => void;
    onCopyNick: () => void;
    copied: boolean;
}