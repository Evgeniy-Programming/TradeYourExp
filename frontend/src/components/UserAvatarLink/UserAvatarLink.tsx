import { Link } from 'react-router';
import classNames from 'classnames';

import style from './style.module.scss';
import Avatar from '../../ui/Avatar/Avatar';

interface UserAvatarLinkProps {
  profileAvatar?: string | null;
  profileId: string;
  username?: string | null;
  profileRaiting?: number | null;
  size?: number;
  className?: string;
}

const UserAvatarLink: React.FC<UserAvatarLinkProps> = ({
  profileAvatar,
  profileId,
  username,
  profileRaiting,
  size = 32,
  className,
}) => {
  const hasRating = typeof profileRaiting === 'number' && !Number.isNaN(profileRaiting);

  return (
    <div className={classNames(style.userAvatar, className)}>
      <Link className={style.userAvatar__profile} to={`/profile/view/${profileId}`}>
        <Avatar src={profileAvatar} username={username} size={size} />
        {username && <p className={style.userAvatar__username}>{username}</p>}
      </Link>

      {hasRating && (
        <Link
          className={style.userAvatar__rating}
          to={`/profile/reviews/view/${username ?? profileId}`}
          title="Отзывы"
        >
          <span className={style.userAvatar__star}>★</span>
          <span className={style.userAvatar__value}>{profileRaiting.toFixed(2)}</span>
        </Link>
      )}
    </div>
  );
};

export default UserAvatarLink;
