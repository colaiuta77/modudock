// 콘솔의 공통 계정 메뉴와 테마·레이아웃 설정 패널을 제공한다.
import { Check, EllipsisVertical, KeyRound, LogOut, Monitor, Moon, Settings2, Sun, X } from "lucide-react";
import { DropdownMenu, Popover, RadioGroup } from "radix-ui";
import { Button } from "./components/ui/button";
import type { User } from "./api";
import type { DisplayPreferences, useDisplayPreferences } from "./display-preferences";

export function AccountMenu({ user, sidebar = false, mobile = false, compact = false, onPassword, onLogout }: {
  user: User; sidebar?: boolean; mobile?: boolean; compact?: boolean; onPassword: () => void; onLogout: () => void;
}) {
  const initial = Array.from(user.username)[0]?.toUpperCase() || "?";
  const role = user.role === "admin" ? "관리자" : user.role === "operator" ? "운영자" : "조회자";
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild>
        <button className={`account-trigger ${sidebar ? "sidebar-account" : "header-account"} ${compact ? "compact" : ""}`}
          aria-label={sidebar ? "사이드바 계정 메뉴" : "상단 계정 메뉴"} title={`${user.username} · ${role}`}>
          <span className="account-avatar" aria-hidden="true">{initial}</span>
          {!compact && <span className="account-copy"><strong>{user.username}</strong><small>{role}</small></span>}
          {sidebar && !compact && <EllipsisVertical size={16} aria-hidden="true" />}
        </button>
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content className="console-menu account-menu" side={mobile ? "top" : sidebar ? "right" : "bottom"} align="end" sideOffset={8} collisionPadding={12}>
          <DropdownMenu.Label className="account-menu-label">
            <span className="account-avatar" aria-hidden="true">{initial}</span>
            <span className="account-copy"><strong>{user.username}</strong><small>{role}</small></span>
          </DropdownMenu.Label>
          <DropdownMenu.Separator className="menu-separator" />
          <DropdownMenu.Item className="console-menu-item" onSelect={onPassword}><KeyRound />비밀번호 변경</DropdownMenu.Item>
          <DropdownMenu.Item className="console-menu-item danger" onSelect={onLogout}><LogOut />로그아웃</DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
}

type PreferenceControls = ReturnType<typeof useDisplayPreferences>;
const themes = [{ value: "light", title: "라이트", icon: Sun }, { value: "dark", title: "다크", icon: Moon }, { value: "system", title: "시스템", icon: Monitor }] as const;
export function ThemeMenu({ preferences, update }: Pick<PreferenceControls, "preferences" | "update">) {
  const Icon = themes.find(theme => theme.value === preferences.theme)!.icon;
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger asChild><Button size="icon" variant="ghost" aria-label="테마 선택" title="테마 선택"><Icon /></Button></DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content className="console-menu theme-menu" align="end" sideOffset={8} collisionPadding={12}>
          <DropdownMenu.RadioGroup value={preferences.theme} onValueChange={value => update({ theme: value as DisplayPreferences["theme"] })}>
            {themes.map(theme => <DropdownMenu.RadioItem key={theme.value} value={theme.value} className="console-menu-item theme-option">
              <theme.icon />{theme.title}<DropdownMenu.ItemIndicator className="theme-check"><Check /></DropdownMenu.ItemIndicator>
            </DropdownMenu.RadioItem>)}
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  );
}

function PreferenceChoice({ label, value, options, onChange }: {
  label: string; value: string; options: readonly (readonly [string, string])[]; onChange: (value: string) => void;
}) {
  return <div className="preference-field"><span>{label}</span>
    <RadioGroup.Root className="preference-options" aria-label={label} value={value} onValueChange={onChange}>
      {options.map(([id, title]) => <RadioGroup.Item key={id} className="preference-option" value={id}>{title}</RadioGroup.Item>)}
    </RadioGroup.Root>
  </div>;
}

export function PreferencesPanel({ preferences, update, reset, storageError }: PreferenceControls) {
  return <Popover.Root>
    <Popover.Trigger asChild><Button size="icon" variant="ghost" aria-label="화면 설정" title="화면 설정"><Settings2 /></Button></Popover.Trigger>
    <Popover.Portal>
      <Popover.Content className="preferences-panel" aria-label="표시 설정" align="end" sideOffset={8} collisionPadding={12}>
        <div className="preferences-heading"><div><h2>표시 설정</h2><p>이 브라우저에서 계정별로 기억합니다.</p></div>
          <Popover.Close asChild><Button size="icon-sm" variant="ghost" aria-label="표시 설정 닫기"><X /></Button></Popover.Close>
        </div>
        <PreferenceChoice label="테마 모드" value={preferences.theme} options={[["light", "라이트"], ["dark", "다크"], ["system", "시스템"]]} onChange={theme => update({ theme: theme as DisplayPreferences["theme"] })} />
        <PreferenceChoice label="페이지 레이아웃" value={preferences.pageLayout} options={[["centered", "가운데 정렬"], ["full", "전체 너비"]]} onChange={pageLayout => update({ pageLayout: pageLayout as DisplayPreferences["pageLayout"] })} />
        <PreferenceChoice label="상단바 동작" value={preferences.navbar} options={[["sticky", "고정"], ["scroll", "스크롤"]]} onChange={navbar => update({ navbar: navbar as DisplayPreferences["navbar"] })} />
        <PreferenceChoice label="사이드바 스타일" value={preferences.sidebarStyle} options={[["inset", "인셋"], ["sidebar", "사이드바"], ["floating", "플로팅"]]} onChange={sidebarStyle => update({ sidebarStyle: sidebarStyle as DisplayPreferences["sidebarStyle"] })} />
        <PreferenceChoice label="사이드바 접기 모드" value={preferences.collapseMode} options={[["icon", "아이콘"], ["offcanvas", "오프캔버스"]]} onChange={collapseMode => update({ collapseMode: collapseMode as DisplayPreferences["collapseMode"] })} />
        {storageError && <p className="preference-warning" role="status">브라우저 저장소를 사용할 수 없어 현재 탭에만 적용됩니다.</p>}
        <Button variant="outline" className="preferences-reset" onClick={reset}>기본값 복원</Button>
      </Popover.Content>
    </Popover.Portal>
  </Popover.Root>;
}
